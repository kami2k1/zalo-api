package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"time"

	zalo "github.com/kami2k1/zalo-api"
	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/model"
)

type loginStatus struct {
	mu         sync.RWMutex
	State      string `json:"state"`
	Generation int    `json:"generation"`
	HasQR      bool   `json:"hasQR"`
	Message    string `json:"message"`
}

func (s *loginStatus) update(state, message string, hasQR bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if state == string(zalo.QRStateWaitingScan) {
		s.Generation++
	}
	s.State = state
	s.Message = message
	s.HasQR = hasQR
}

func (s *loginStatus) snapshot() map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return map[string]any{"state": s.State, "generation": s.Generation, "hasQR": s.HasQR, "message": s.Message}
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Login stopped: %v\n", err)
		os.Exit(1)
	}
}

type liveChecks struct {
	smoke    bool
	testSelf bool
	peer     model.ID
}

func (o *liveChecks) register(fs *flag.FlagSet) {
	fs.BoolVar(&o.smoke, "smoke", false, "run read-only API checks and keepalive after login")
	fs.BoolVar(&o.testSelf, "test-self", false, "send test messages to yourself, react and attempt to undo them")
	fs.Func("peer", "send real test messages, media and calls to this peer UID", func(uid string) error {
		n, err := strconv.ParseUint(uid, 10, 64)
		if err != nil || n == 0 {
			return errors.New("peer must be a positive numeric UID")
		}
		o.peer = model.ID(uid)
		return nil
	})
}

func run() error {
	sessionPath := flag.String("session", "session.json", "private session file")
	qrPath := flag.String("qr", "login-qr.png", "PNG copy of the current login QR")
	proxyURL := flag.String("proxy", "", "optional HTTP or SOCKS5 proxy URL")
	forceQR := flag.Bool("force-qr", false, "request a fresh QR instead of using saved credentials")
	listen := flag.Bool("listen", true, "connect to WebSocket after login")
	verifyExit := flag.Bool("verify-exit", false, "exit after WebSocket connection verification")
	var checks liveChecks
	checks.register(flag.CommandLine)
	address := flag.String("ui", "127.0.0.1:0", "loopback address for the QR page")
	wait := flag.Duration("wait", 30*time.Minute, "maximum time to wait for phone login")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	qrFile, err := filepath.Abs(*qrPath)
	if err != nil {
		return err
	}
	sessionFile, err := filepath.Abs(*sessionPath)
	if err != nil {
		return err
	}
	status := &loginStatus{State: "starting", Message: "Đang chuẩn bị đăng nhập."}
	pageURL, closePage, err := serveQRPage(*address, qrFile, status)
	if err != nil {
		return err
	}
	defer closePage()
	fmt.Printf("QR page: %s\nQR PNG: %s\nSession: %s\n", pageURL, qrFile, sessionFile)
	fmt.Println("Open the QR page and scan with Zalo on your phone. Leave this process running.")

	client, err := zalo.NewClient(zalo.Config{SessionFile: sessionFile, ProxyURL: *proxyURL, Output: io.Discard})
	if err != nil {
		return err
	}
	defer client.Close()
	client.Handle.OnConnected(func(_ context.Context, _ event.Connected) {
		status.update("connected", "Đã đăng nhập và kết nối WebSocket.", false)
		fmt.Println("WebSocket connected.")
		if *verifyExit {
			stop()
		}
	})
	client.Handle.OnDisconnected(func(_ context.Context, ev event.Disconnected) {
		status.update("disconnected", fmt.Sprintf("Mất kết nối WebSocket (code %d), thử lại: %t.", ev.Code, ev.WillRetry), false)
		fmt.Printf("WebSocket disconnected (code=%d retry=%t err=%v)\n", ev.Code, ev.WillRetry, ev.Err)
	})
	client.Handle.OnError(func(_ context.Context, err error) {
		fmt.Printf("WebSocket/Event error: %v\n", err)
	})

	loginCtx, cancelLogin := context.WithTimeout(ctx, *wait)
	defer cancelLogin()
	options := zalo.LoginQROptions{
		SavePNGPath: qrFile,
		Force:       *forceQR,
		OnState: func(state zalo.QRState) {
			message := "Đang lấy QR từ Zalo."
			switch state {
			case zalo.QRStateWaitingScan:
				message = "Mở Zalo trên điện thoại → Quét mã QR này."
			case zalo.QRStateWaitingConfirm:
				message = "Đã nhận lượt quét. Xác nhận đăng nhập trên điện thoại."
			case zalo.QRStateAuthenticated:
				message = "Đăng nhập thành công. Session đã lưu riêng trên máy này."
			}
			status.update(string(state), message, state == zalo.QRStateWaitingScan)
			fmt.Printf("Login state: %s\n", state)
		},
	}
	for {
		err = client.Auth.LoginQR(loginCtx, options)
		if err == nil {
			break
		}
		if loginCtx.Err() != nil {
			status.update("stopped", "Đã dừng chờ đăng nhập. Chạy lại chương trình để tiếp tục.", false)
			return loginCtx.Err()
		}
		if !errors.Is(err, zalo.ErrQRExpired) {
			status.update("error", "Đăng nhập lỗi. Xem mã lỗi trong terminal; chưa có phiên đăng nhập thành công.", false)
			return err
		}
		status.update("renewing", "QR hết hạn. Đang xin mã mới; trang sẽ tự cập nhật.", false)
		fmt.Println("QR expired; requesting a fresh QR.")
		timer := time.NewTimer(2 * time.Second)
		select {
		case <-loginCtx.Done():
			timer.Stop()
			return loginCtx.Err()
		case <-timer.C:
		}
		options.Force = true
	}
	fmt.Println("Login completed; private session saved.")
	status.update("authenticated", "Đăng nhập thành công.", false)
	if checks.smoke || checks.testSelf {
		runSmokeTests(ctx, client, status, checks.testSelf)
	}
	if !checks.peer.IsEmpty() {
		status.update("peer_testing", "Đang gửi tin, tệp và gọi thử đến tài khoản đã chỉ định.", false)
		runPeerTests(ctx, client, checks.peer)
		status.update("peer_tested", "Đã chạy xong kiểm thử với tài khoản chỉ định. Xem kết quả trong terminal.", false)
	}
	if *listen {
		if err := client.Listen(ctx); err != nil && !errors.Is(err, context.Canceled) {
			status.update("listen_error", "Đã đăng nhập, nhưng kiểm tra WebSocket chưa thành công. Session vẫn được giữ.", false)
			fmt.Fprintf(os.Stderr, "WebSocket verification failed: %v\n", err)
		}
	}
	if ctx.Err() == nil && *listen {
		fmt.Println("QR status page remains open. Press Ctrl-C to stop.")
		<-ctx.Done()
	}
	return nil
}

func runSmokeTests(ctx context.Context, client *zalo.Client, status *loginStatus, testSelf bool) {
	type check struct {
		name string
		fn   func(context.Context) error
	}
	checks := []check{
		{"Profile.GetMe", func(c context.Context) error { _, err := client.Profile.GetMe(c); return err }},
		{"Profile.GetOnlineFriends", func(c context.Context) error { _, err := client.Profile.GetOnlineFriends(c); return err }},
		{"Profile.GetFriends", func(c context.Context) error { _, err := client.Profile.GetFriends(c, 1, 50, 0); return err }},
		{"Profile.GetCloseFriends", func(c context.Context) error { _, err := client.Profile.GetCloseFriends(c); return err }},
		{"Profile.GetMute", func(c context.Context) error { _, err := client.Profile.GetMute(c); return err }},
		{"Setting.GetMe", func(c context.Context) error { _, err := client.Setting.GetMe(c); return err }},
		{"Auth.CheckHasPassword", func(c context.Context) error { _, err := client.Auth.CheckHasPassword(c); return err }},
		{"Group.ListV3", func(c context.Context) error { _, err := client.Group.ListV3(c, 1); return err }},
		{"Group.ListV4", func(c context.Context) error { _, err := client.Group.ListV4(c); return err }},
		{"Group.ListInviteBox", func(c context.Context) error {
			_, err := client.Group.ListInviteBox(c, zalo.GroupInviteBoxListReq{})
			return err
		}},
		{"Friend.ListRecommendsV2", func(c context.Context) error { _, err := client.Friend.ListRecommendsV2(c); return err }},
		{"Friend.ListSentRequests", func(c context.Context) error { _, err := client.Friend.ListSentRequests(c); return err }},
		{"Friend.GetLastReadContactTab", func(c context.Context) error { _, err := client.Friend.GetLastReadContactTab(c); return err }},
		{"Friend.ListBlockedV2", func(c context.Context) error {
			_, err := client.Friend.ListBlockedV2(c, zalo.FriendBlockListReq{})
			return err
		}},
		{"Conv.GetUnreadMarks", func(c context.Context) error { _, err := client.Conv.GetUnreadMarks(c); return err }},
		{"Conv.ListPinned", func(c context.Context) error { _, err := client.Conv.ListPinned(c); return err }},
		{"Conv.ListHidden", func(c context.Context) error { _, err := client.Conv.ListHidden(c); return err }},
		{"Conv.GetAutoDelete", func(c context.Context) error { _, err := client.Conv.GetAutoDelete(c); return err }},
		{"Conv.ListArchived", func(c context.Context) error { _, err := client.Conv.ListArchived(c, 0); return err }},
		{"Label.Get", func(c context.Context) error { _, err := client.Label.Get(c); return err }},
		{"Alias.ListV2", func(c context.Context) error { _, err := client.Alias.ListV2(c); return err }},
		{"QuickMsg.List", func(c context.Context) error { _, err := client.QuickMsg.List(c, 0); return err }},
		{"AutoReply.List", func(c context.Context) error { _, err := client.AutoReply.List(c, 0); return err }},
		{"Sticker.ListCategoriesV2", func(c context.Context) error { _, err := client.Sticker.ListCategoriesV2(c, 0); return err }},
		{"Sticker.ListRecommended", func(c context.Context) error { _, err := client.Sticker.ListRecommended(c); return err }},
		{"Sticker.GiphyCategories", func(c context.Context) error { _, err := client.Sticker.GiphyCategories(c); return err }},
		{"Cloud.GetBackupMsgInfo", func(c context.Context) error { _, err := client.Cloud.GetBackupMsgInfo(c); return err }},
		{"Translate.GetSetting", func(c context.Context) error { _, err := client.Translate.GetSetting(c); return err }},
		{"Setting.ListRecentSearch", func(c context.Context) error { _, err := client.Setting.ListRecentSearch(c); return err }},
		{"Setting.GetSeasonalSetting", func(c context.Context) error { _, err := client.Setting.GetSeasonalSetting(c); return err }},
		{"Transfer.GetConfig", func(c context.Context) error { _, err := client.Transfer.GetConfig(c); return err }},
		{"Message.KeepAlive", func(c context.Context) error { return client.Message.KeepAlive(c) }},
		{"Message.FetchImportant", func(c context.Context) error { _, err := client.Message.FetchImportant(c, 0, 20); return err }},
	}
	if testSelf {
		status.update("testing", "Đang gửi tin thử cho chính tài khoản và kiểm tra thu hồi.", false)
		selfID := client.SelfID()
		var sentMsg *model.SendResult
		var quotedMsg *model.SendResult
		var linkMsg *model.SendResult
		checks = append(checks,
			check{"Message.Typing", func(c context.Context) error {
				return client.Message.Typing(c, selfID)
			}},
			check{"Message.ParseLink", func(c context.Context) error {
				_, err := client.Message.ParseLink(c, "https://zalo.me")
				return err
			}},
			check{"Message.SendText", func(c context.Context) error {
				res, err := client.Message.SendText(c, zalo.SendTextReq{ToUID: selfID, Text: "[zalo-api smoke test]"})
				if err != nil {
					return err
				}
				sentMsg = res
				if sentMsg == nil || sentMsg.MsgID.IsEmpty() {
					return errors.New("empty msgId from SendText")
				}
				return nil
			}},
			check{"Message.GetStatus", func(c context.Context) error {
				if sentMsg == nil || sentMsg.MsgID.IsEmpty() {
					return errors.New("no sent message for GetStatus")
				}
				_, err := client.Message.GetStatus(c, selfID, sentMsg.MsgID, sentMsg.ClientID)
				return err
			}},
			check{"Message.React", func(c context.Context) error {
				if sentMsg == nil || sentMsg.MsgID.IsEmpty() {
					return errors.New("no sent message to react to")
				}
				_, err := client.Message.React(c, zalo.ReactReq{
					ToUID:    selfID,
					MsgID:    sentMsg.MsgID,
					CliMsgID: sentMsg.ClientID,
					Icon:     model.ReactHeart,
				})
				return err
			}},
			check{"Message.Quote", func(c context.Context) error {
				if sentMsg == nil || sentMsg.MsgID.IsEmpty() {
					return errors.New("no sent message to quote")
				}
				res, err := client.Message.Quote(c, zalo.SendQuoteReq{
					ToUID: selfID,
					Text:  "[zalo-api quote smoke test]",
					Quote: model.QuoteRef{
						OwnerUID:   selfID,
						MsgID:      sentMsg.MsgID,
						CliMsgID:   sentMsg.ClientID,
						CliMsgType: 1,
						Timestamp:  time.Now().UnixMilli(),
						Text:       "[zalo-api smoke test]",
					},
				})
				if err != nil {
					return err
				}
				quotedMsg = res
				if quotedMsg == nil || quotedMsg.MsgID.IsEmpty() {
					return errors.New("empty msgId from Quote")
				}
				return nil
			}},
			check{"Message.SendLink", func(c context.Context) error {
				res, err := client.Message.SendLink(c, zalo.SendLinkReq{
					ToUID:       selfID,
					Text:        "https://zalo.me",
					URL:         "https://zalo.me",
					Title:       "Zalo",
					Description: "Zalo PC",
					Source:      "zalo.me",
					Media:       map[string]any{},
				})
				if err != nil {
					return err
				}
				linkMsg = res
				if linkMsg == nil || linkMsg.MsgID.IsEmpty() {
					return errors.New("empty msgId from SendLink")
				}
				return nil
			}},
			check{"Message.Undo", func(c context.Context) error {
				if linkMsg != nil && !linkMsg.MsgID.IsEmpty() {
					if _, err := client.Message.Undo(c, zalo.UndoReq{ToUID: selfID, MsgID: linkMsg.MsgID, CliMsgID: linkMsg.ClientID}); err != nil {
						return err
					}
				}
				if quotedMsg != nil && !quotedMsg.MsgID.IsEmpty() {
					if _, err := client.Message.Undo(c, zalo.UndoReq{ToUID: selfID, MsgID: quotedMsg.MsgID, CliMsgID: quotedMsg.ClientID}); err != nil {
						return err
					}
				}
				if sentMsg == nil || sentMsg.MsgID.IsEmpty() {
					return errors.New("no sent message to undo")
				}
				_, err := client.Message.Undo(c, zalo.UndoReq{ToUID: selfID, MsgID: sentMsg.MsgID, CliMsgID: sentMsg.ClientID})
				return err
			}},
		)
	}
	passed := 0
	failed := 0
	fmt.Println("=== Running Live API Smoke Tests ===")
	for _, chk := range checks {
		callCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		err := chk.fn(callCtx)
		cancel()
		if err != nil {
			failed++
			fmt.Printf("[FAIL] %s: %v\n", chk.name, err)
		} else {
			passed++
			fmt.Printf("[PASS] %s\n", chk.name)
		}
	}
	summary := fmt.Sprintf("API Smoke Tests: %d/%d PASS (%d FAIL).", passed, len(checks), failed)
	fmt.Println(summary)
	status.update("smoke_tested", summary, false)
}

func generateSamplePNG(width, height int) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	seed := uint8(time.Now().UnixNano() & 0xff)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r := uint8((x*255)/width) ^ seed
			g := uint8((y * 255) / height)
			b := uint8(((x + y) * 255) / (width + height))
			if (x/20+y/20)%2 == 0 {
				r = 255 - r
			}
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func generateSampleWAV(durationSec int) []byte {
	sampleRate := 16000
	numSamples := sampleRate * durationSec
	dataSize := numSamples * 2
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(36+dataSize))
	buf.WriteString("WAVEfmt ")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(16))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(sampleRate))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(sampleRate*2))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(2))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(16))
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(dataSize))
	for i := 0; i < numSamples; i++ {
		t := float64(i) / float64(sampleRate)
		freq := 440.0
		if i > numSamples/2 {
			freq = 587.33
		}
		sample := int16(math.Sin(2*math.Pi*freq*t) * 14000)
		_ = binary.Write(&buf, binary.LittleEndian, sample)
	}
	return buf.Bytes()
}

func generateSampleMP3() []byte {
	frameHeader := []byte{0xff, 0xfb, 0x90, 0x64}
	frameSize := 417
	var buf bytes.Buffer
	seed := byte(time.Now().UnixNano() & 0xff)
	for f := 0; f < 60; f++ {
		buf.Write(frameHeader)
		payload := make([]byte, frameSize-len(frameHeader))
		for i := range payload {
			payload[i] = byte((i+f)&0xff) ^ seed
		}
		buf.Write(payload)
	}
	return buf.Bytes()
}

func runPeerTests(ctx context.Context, client *zalo.Client, peerID model.ID) {
	type check struct {
		name string
		fn   func(context.Context) error
	}
	pngBytes, _ := generateSamplePNG(320, 180)
	wavBytes := generateSampleWAV(2)
	mp3Bytes := generateSampleMP3()

	var uploadedPhoto *model.UploadedPhoto
	var keepMsg *model.SendResult

	checks := []check{
		{"Peer.Typing", func(c context.Context) error {
			return client.Message.Typing(c, peerID)
		}},
		{"Peer.SendText+Undo", func(c context.Context) error {
			res, err := client.Message.SendText(c, zalo.SendTextReq{
				ToUID: peerID,
				Text:  "[Bot Test] Tin nhắn này sẽ tự thu hồi (Undo) sau 2 giây...",
			})
			if err != nil {
				return err
			}
			if res == nil || res.MsgID.IsEmpty() {
				return errors.New("empty msgId from SendText")
			}
			time.Sleep(2 * time.Second)
			_, err = client.Message.Undo(c, zalo.UndoReq{
				ToUID:    peerID,
				MsgID:    res.MsgID,
				CliMsgID: res.ClientID,
			})
			return err
		}},
		{"Peer.SendText+React+Quote", func(c context.Context) error {
			res, err := client.Message.SendText(c, zalo.SendTextReq{
				ToUID: peerID,
				Text:  "[Bot Test] Kiểm tra tự động: Text + React + Quote + Hình ảnh + Âm thanh + Cuộc gọi",
			})
			if err != nil {
				return err
			}
			keepMsg = res
			if _, err := client.Message.React(c, zalo.ReactReq{
				ToUID:    peerID,
				MsgID:    keepMsg.MsgID,
				CliMsgID: keepMsg.ClientID,
				Icon:     model.ReactHeart,
			}); err != nil {
				return err
			}
			_, err = client.Message.Quote(c, zalo.SendQuoteReq{
				ToUID: peerID,
				Text:  "[Bot Test] Trả lời trích dẫn (Quote) thành công!",
				Quote: model.QuoteRef{
					OwnerUID:   client.SelfID(),
					MsgID:      keepMsg.MsgID,
					CliMsgID:   keepMsg.ClientID,
					CliMsgType: 1,
					Timestamp:  time.Now().UnixMilli(),
					Text:       "[Bot Test] Kiểm tra tự động: Text + React + Quote + Hình ảnh + Âm thanh + Cuộc gọi",
				},
			})
			return err
		}},
		{"Peer.SendSticker", func(c context.Context) error {
			res, err := client.Message.SendSticker(c, zalo.SendStickerReq{
				ToUID:     peerID,
				StickerID: 18009,
				CateID:    10130,
				Type:      7,
			})
			if err != nil {
				return err
			}
			if res == nil || res.MsgID.IsEmpty() {
				return errors.New("empty msgId from SendSticker")
			}
			return nil
		}},
		{"Peer.SendContact", func(c context.Context) error {
			res, err := client.Message.SendContact(c, zalo.SendContactReq{
				ToUID:      peerID,
				ContactUID: client.SelfID(),
			})
			if err != nil {
				return err
			}
			if res == nil || res.MsgID.IsEmpty() {
				return errors.New("empty msgId from SendContact")
			}
			return nil
		}},
		{"Peer.Forward", func(c context.Context) error {
			_, err := client.Message.Forward(c, zalo.ForwardReq{
				ToUID:   peerID,
				MsgType: 8,
				MsgInfo: `{"message":"[Bot Test] Chuyển tiếp tin nhắn (Forward) thành công!"}`,
			})
			return err
		}},
		{"Peer.UploadAndSendPhoto", func(c context.Context) error {
			up, err := client.File.UploadPhoto(c, zalo.UploadChunkReq{
				TargetID: peerID,
				FileName: "bot-image.png",
				Content:  pngBytes,
			})
			if err != nil {
				return fmt.Errorf("UploadPhoto: %w", err)
			}
			fmt.Printf("   -> UploadPhoto raw: %s\n", string(up.Raw))
			uploadedPhoto = up
			if up.NormalURL != "" || up.HDURL != "" {
				res, err := client.File.SendPhotoOriginal(c, zalo.SendPhotoReq{
					TargetID:  peerID,
					PhotoID:   up.PhotoID,
					NormalURL: up.NormalURL,
					HDURL:     up.HDURL,
					ThumbURL:  up.ThumbURL,
					Width:     320,
					Height:    180,
					Caption:   "[Bot Test] Hình ảnh chèn sẵn (UploadPhoto + SendPhotoOriginal)",
				})
				if err != nil {
					return fmt.Errorf("SendPhotoOriginal: %w", err)
				}
				fmt.Printf("   -> SendPhotoOriginal msgId=%s\n", res.MsgID)
				return nil
			}
			res, err := client.File.SendPhoto(c, zalo.SendPhotoReq{
				TargetID: peerID,
				FileName: "bot-image.png",
				Content:  pngBytes,
				Width:    320,
				Height:   180,
				Caption:  "[Bot Test] Hình ảnh chèn sẵn (SendPhoto multipart)",
			})
			if err != nil {
				return fmt.Errorf("SendPhoto: %w", err)
			}
			fmt.Printf("   -> SendPhoto msgId=%s\n", res.MsgID)
			return nil
		}},
		{"Peer.SendPhotoURL", func(c context.Context) error {
			imgURL := "https://stc-zaloprofile.zdn.vn/pc/v1/images/zalo_sharelogo.png"
			if uploadedPhoto != nil && uploadedPhoto.HDURL != "" {
				imgURL = uploadedPhoto.HDURL
			} else if uploadedPhoto != nil && uploadedPhoto.NormalURL != "" {
				imgURL = uploadedPhoto.NormalURL
			}
			res, err := client.File.SendPhotoURL(c, zalo.SendPhotoURLReq{
				TargetID: peerID,
				URL:      imgURL,
				ThumbURL: imgURL,
				Width:    320,
				Height:   180,
				Caption:  "[Bot Test] Hình ảnh từ URL (SendPhotoURL)",
			})
			if err != nil {
				return err
			}
			fmt.Printf("   -> SendPhotoURL msgId=%s\n", res.MsgID)
			return nil
		}},
		{"Peer.UploadAndSendAudioFile", func(c context.Context) error {
			raw, err := client.File.UploadAsyncChunk(c, zalo.UploadChunkReq{
				TargetID: peerID,
				FileName: "bot-audio-440hz.wav",
				Content:  wavBytes,
			})
			if err != nil {
				return fmt.Errorf("UploadAsyncChunk: %w", err)
			}
			fmt.Printf("   -> UploadAsyncChunk raw: %s\n", string(raw))
			var upInfo struct {
				FileID  model.ID `json:"fileId"`
				URL     string   `json:"url"`
				FileURL string   `json:"fileUrl"`
			}
			_ = json.Unmarshal(raw, &upInfo)
			fURL := upInfo.URL
			if fURL == "" {
				fURL = upInfo.FileURL
			}
			if fURL != "" {
				res, err := client.File.SendAsyncFile(c, zalo.SendFileReq{
					TargetID: peerID,
					FileID:   upInfo.FileID.String(),
					FileURL:  fURL,
					FileName: "bot-audio-440hz.wav",
					FileSize: int64(len(wavBytes)),
					Checksum: zalo.FileMD5Checksum(wavBytes),
					Ext:      "wav",
					FType:    1,
				})
				if err != nil {
					return fmt.Errorf("SendAsyncFile: %w", err)
				}
				fmt.Printf("   -> SendAsyncFile msgId=%s\n", res.MsgID)
				return nil
			}
			return fmt.Errorf("UploadAsyncChunk returned no url: %s", string(raw))
		}},
		{"Peer.UploadAndSendVoice", func(c context.Context) error {
			raw, err := client.File.UploadVoice(c, zalo.UploadChunkReq{
				TargetID: peerID,
				FileName: "voice.aac",
				Content:  mp3Bytes,
			})
			if err != nil {
				fmt.Printf("   -> UploadVoice err: %v\n", err)
			} else {
				fmt.Printf("   -> UploadVoice raw: %s\n", string(raw))
			}
			res, err := client.File.SendVoice(c, zalo.SendVoiceReq{
				TargetID: peerID,
				FileName: "voice.mp3",
				Content:  mp3Bytes,
			})
			if err != nil {
				fmt.Printf("   -> SendVoice multipart err: %v\n", err)
				return err
			}
			fmt.Printf("   -> SendVoice msgId=%s raw=%s\n", res.MsgID, string(res.Raw))
			return nil
		}},
		{"Peer.VoiceCall", func(c context.Context) error {
			info, err := client.Call.RequestCall(c, peerID, zalo.CallTypeVoice, 0)
			if err != nil {
				return fmt.Errorf("RequestCall(Voice): %w", err)
			}
			fmt.Printf("   -> RequestCall(Voice) raw: %s\n", string(info.Raw))
			ringRaw, err := client.Call.RingCall(c, peerID, zalo.CallTypeVoice, info)
			if err != nil {
				return fmt.Errorf("RingCall(Voice): %w", err)
			}
			fmt.Printf("   -> RingCall(Voice) raw: %s\n", string(ringRaw))
			time.Sleep(4 * time.Second)
			cancelRaw, err := client.Call.CancelCall(c, peerID, info.CallID, zalo.CallTypeVoice)
			if err != nil {
				return fmt.Errorf("CancelCall(Voice): %w", err)
			}
			fmt.Printf("   -> CancelCall(Voice) raw: %s\n", string(cancelRaw))
			return nil
		}},
		{"Peer.VideoCall", func(c context.Context) error {
			info, err := client.Call.RequestCall(c, peerID, zalo.CallTypeVideo, 0)
			if err != nil {
				return fmt.Errorf("RequestCall(Video): %w", err)
			}
			fmt.Printf("   -> RequestCall(Video) raw: %s\n", string(info.Raw))
			ringRaw, err := client.Call.RingCall(c, peerID, zalo.CallTypeVideo, info)
			if err != nil {
				return fmt.Errorf("RingCall(Video): %w", err)
			}
			fmt.Printf("   -> RingCall(Video) raw: %s\n", string(ringRaw))
			time.Sleep(4 * time.Second)
			cancelRaw, err := client.Call.CancelCall(c, peerID, info.CallID, zalo.CallTypeVideo)
			if err != nil {
				return fmt.Errorf("CancelCall(Video): %w", err)
			}
			fmt.Printf("   -> CancelCall(Video) raw: %s\n", string(cancelRaw))
			return nil
		}},
	}

	fmt.Printf("=== Running Live Peer Tests against UID %s ===\n", peerID)
	passed := 0
	failed := 0
	for _, chk := range checks {
		callCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
		err := chk.fn(callCtx)
		cancel()
		if err != nil {
			failed++
			fmt.Printf("[FAIL] %s: %v\n", chk.name, err)
		} else {
			passed++
			fmt.Printf("[PASS] %s\n", chk.name)
		}
	}
	fmt.Printf("Live Peer Tests: %d/%d PASS (%d FAIL)\n", passed, len(checks), failed)
}

func serveQRPage(address, qrFile string, status *loginStatus) (string, func(), error) {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return "", nil, err
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return "", nil, errors.New("QR page must bind to a loopback IP")
	}
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return "", nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, qrPageHTML)
		case "/status":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(status.snapshot())
		case "/qr.png":
			if ready, _ := status.snapshot()["hasQR"].(bool); !ready {
				http.NotFound(w, r)
				return
			}
			data, err := os.ReadFile(qrFile)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(data)
		default:
			http.NotFound(w, r)
		}
	})
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = server.Serve(listener) }()
	return "http://" + listener.Addr().String(), func() { _ = server.Close() }, nil
}

const qrPageHTML = `<!doctype html>
<html lang="vi"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Zalo API — Đăng nhập QR</title>
<style>body{margin:0;background:#f1f5fb;color:#142338;font:17px system-ui,sans-serif}main{max-width:600px;margin:40px auto;padding:28px;text-align:center;background:white;border-radius:18px}h1{font-size:27px;margin:8px}#qr{width:min(420px,90%);height:auto;image-rendering:pixelated}#state{font-size:14px;color:#52667a}#message{min-height:50px}small{display:block;margin-top:24px;color:#52667a;line-height:1.6}</style></head>
<body><main><h1>Đăng nhập Zalo API</h1><p id="message">Đang chuẩn bị mã QR…</p><img id="qr" alt="Mã QR đăng nhập Zalo" hidden><p id="state">starting</p><small>Trang chỉ chạy trên máy này. Quét bằng Zalo trên điện thoại và xác nhận đăng nhập.<br>Chỉ gửi tin thử khi bật -test-self hoặc -peer. Không chia sẻ QR hoặc file session.</small></main>
<script>let generation=-1;async function refresh(){try{const s=await(await fetch('/status',{cache:'no-store'})).json();document.getElementById('message').textContent=s.message;document.getElementById('state').textContent=s.state;const img=document.getElementById('qr');img.hidden=!s.hasQR;if(s.hasQR&&generation!==s.generation){generation=s.generation;img.src='/qr.png?generation='+generation}}catch(e){document.getElementById('message').textContent='Chương trình đã dừng. Hãy chạy lại để lấy QR.';document.getElementById('qr').hidden=true}}refresh();setInterval(refresh,1000);</script></body></html>`
