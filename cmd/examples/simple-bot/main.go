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
	"log"
	"math"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	zalo "github.com/kami2k1/zalo-api"
	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/model"
)

func main() {
	sessionPath := flag.String("session", "session.json", "path to session.json")
	qrPath := flag.String("qr", "login-qr.png", "path to save QR PNG if login is needed")
	flag.Parse()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	client, err := zalo.NewClient(zalo.Config{
		SessionFile:     *sessionPath,
		AutoAckQueue:    true,
		SkipOldMessages: true,
		HandlerWorkers:  16,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	err = client.Auth.LoginQR(ctx, zalo.LoginQROptions{
		PrintTerminal: true,
		SavePNGPath:   *qrPath,
	})
	if err != nil {
		log.Fatal(err)
	}

	me, err := client.Profile.GetMe(ctx)
	if err == nil && me != nil {
		log.Printf("[bot] Đã đăng nhập: %s (UID: %s)", me.DisplayName, client.SelfID())
	} else {
		log.Printf("[bot] Đã đăng nhập (UID: %s)", client.SelfID())
	}

	client.Handle.OnConnected(func(_ context.Context, ev event.Connected) {
		log.Printf("[bot] WebSocket connected: %s (reconnected=%t)", ev.Endpoint, ev.Reconnected)
		zalo.WarmMediaCache(zalo.MediaCallConfig{IsVideo: true, Playlist: callPlaylist(), VideoAspect: "auto"})
		zalo.WarmMediaCache(zalo.MediaCallConfig{IsVideo: true, Playlist: callPlaylistDir("16x9"), VideoAspect: "auto"})
		log.Printf("[bot] Lệnh hỗ trợ: !ping, !me, !quote, !heart, !undo, !sticker, !card, !forward, !img, !audio, !voice, !call, !videocall, !videocall2")
	})

	client.Handle.OnCallSignal(func(_ context.Context, sig event.CallSignal) {
		data := string(sig.Data)
		if len(data) > 700 {
			data = data[:700] + "..."
		}
		log.Printf("[call-signal] act=%s cmd=%d sub=%d callId=%d caller=%s callee=%s data=%s", sig.Action, sig.Cmd, sig.SubCmd, sig.CallID, sig.CallerID, sig.CalleeID, data)
	})

	client.Call.AutoAnswerMediaCalls(ctx, zalo.AutoAnswerOptions{
		Config: func(ic *zalo.IncomingCall) zalo.MediaCallConfig {
			playlist := callPlaylist()
			return zalo.MediaCallConfig{
				CalleeID:    ic.CallerID,
				IsVideo:     ic.IsVideo,
				Playlist:    playlist,
				VideoAspect: "auto",
				LoopMedia:   true,
				OnLog: func(tag string, msg string) {
					log.Printf("[callee-%d-%s] %s", ic.CallID, tag, msg)
				},
				OnAnswered: func(cid int) {
					log.Printf("[callee-%d] cuộc gọi đã bắt máy & đang stream", cid)
				},
				OnEnded: func(cid int, reason string) {
					log.Printf("[callee-%d] cuộc gọi kết thúc: reason=%s", cid, reason)
				},
			}
		},
		OnError: func(ic *zalo.IncomingCall, err error) {
			log.Printf("[callee-%d] lỗi nhận cuộc gọi: %v", ic.CallID, err)
		},
		OnSession: func(ic *zalo.IncomingCall, sess *zalo.MediaCallSession) {
			log.Printf("[callee-%d] đã chấp nhận cuộc gọi từ %s (video=%v)", ic.CallID, ic.CallerID, ic.IsVideo)
		},
	})

	client.Handle.OnRawFrame(func(_ context.Context, rf event.RawFrame) {
		p := string(rf.Payload)
		if strings.Contains(p, "req") || strings.Contains(p, "friend") || strings.Contains(p, "fr_") || rf.Cmd == 601 || rf.Cmd == 600 {
			if len(p) > 300 {
				p = p[:300] + "..."
			}
			log.Printf("[raw-frame] cmd=%d subCmd=%d payload=%s", rf.Cmd, rf.SubCmd, p)
		}
	})

	client.Handle.OnFriendControl(func(ctx context.Context, ev event.FriendControl) {
		log.Printf("[friend-event] type=%s act=%s uid=%s msg=%q", ev.Type, ev.Action, ev.UID, ev.Message)
		if ev.Type == event.FriendRequestReceived || ev.Action == "req" || ev.Action == "fr_req" {
			log.Printf("[friend] nhận lời mời kết bạn từ %s, đang đồng ý...", ev.UID)
			go func(uid model.ID) {
				reqCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				if err := client.Friend.Accept(reqCtx, uid); err != nil {
					log.Printf("[friend] lỗi đồng ý kết bạn %s: %v", uid, err)
					return
				}
				log.Printf("[friend] đã tự động đồng ý kết bạn thành công với %s", uid)
				_, _ = client.Message.SendText(reqCtx, zalo.SendTextReq{
					ToUID: uid,
					Text:  "Chào bạn! Bot đã tự động chấp nhận lời mời kết bạn. Bạn có thể gọi video hoặc nhắn tin để test bot nhé!",
				})
			}(ev.UID)
		}
	})

	client.Handle.OnDisconnected(func(_ context.Context, ev event.Disconnected) {
		log.Printf("[bot] WebSocket disconnected: code=%d retry=%t err=%v", ev.Code, ev.WillRetry, ev.Err)
	})

	client.Handle.On(func(ctx context.Context, m event.Message) {
		text := strings.TrimSpace(m.Content)
		log.Printf("[msg 1-1] from=%s to=%s self=%t type=%s text=%q", m.UIDFrom, m.IDTo, m.IsSelf, m.MsgType, text)
		targetUID := m.UIDFrom
		if m.IsSelf && !m.IDTo.IsEmpty() {
			targetUID = m.IDTo
		}
		switch text {
		case "!ping":
			startSend := time.Now()
			cliTS, _ := strconv.ParseInt(m.CliMsgID, 10, 64)
			var inboundClient int64 = -1
			if cliTS > 1000000000000 {
				inboundClient = startSend.UnixMilli() - cliTS
			}
			serverDiff := startSend.UnixMilli() - m.TimestampMS
			if inboundClient < 0 || inboundClient > 60000 {
				inboundClient = serverDiff
			}
			if inboundClient <= 0 {
				inboundClient = 1
			}
			latencyText := fmt.Sprintf("pong! 🏓 %dms", inboundClient)
			res, err := client.Message.SendText(ctx, zalo.SendTextReq{
				ToUID: targetUID,
				Text:  latencyText,
			})
			roundTrip := time.Since(startSend).Milliseconds()
			if err != nil {
				log.Printf("[bot] send !ping reply error: %v", err)
			} else {
				log.Printf("[bot] replied %s (msgId=%s, cliDiff=%dms, srvDiff=%dms, apiRTT=%dms)", latencyText, res.MsgID, inboundClient, serverDiff, roundTrip)
			}
		case "!me":
			res, err := client.Message.SendText(ctx, zalo.SendTextReq{
				ToUID: targetUID,
				Text:  fmt.Sprintf("Bot UID: %s | Sender UID: %s", client.SelfID(), m.UIDFrom),
			})
			if err != nil {
				log.Printf("[bot] send !me reply error: %v", err)
			} else {
				log.Printf("[bot] replied !me (msgId=%s)", res.MsgID)
			}
		case "!quote":
			res, err := client.Message.Quote(ctx, zalo.SendQuoteReq{
				ToUID: targetUID,
				Text:  "Trả lời kèm trích dẫn",
				Quote: m.QuoteRef(),
			})
			if err != nil {
				log.Printf("[bot] send !quote reply error: %v", err)
			} else {
				log.Printf("[bot] replied !quote (msgId=%s)", res.MsgID)
			}
		case "!heart":
			_, err := client.Message.React(ctx, zalo.ReactReq{
				ToUID:    targetUID,
				MsgID:    m.MsgID,
				CliMsgID: m.CliMsgID,
				Icon:     model.ReactHeart,
			})
			if err != nil {
				log.Printf("[bot] send !heart react error: %v", err)
			} else {
				log.Printf("[bot] reacted heart to msgId=%s", m.MsgID)
			}
		case "!undo":
			res, err := client.Message.SendText(ctx, zalo.SendTextReq{
				ToUID: targetUID,
				Text:  "Tin nhắn này sẽ tự thu hồi (Undo) sau 2 giây...",
			})
			if err != nil {
				log.Printf("[bot] send !undo text error: %v", err)
				return
			}
			time.Sleep(2 * time.Second)
			if _, err := client.Message.Undo(ctx, zalo.UndoReq{
				ToUID:    targetUID,
				MsgID:    res.MsgID,
				CliMsgID: res.ClientID,
			}); err != nil {
				log.Printf("[bot] undo error: %v", err)
			} else {
				log.Printf("[bot] undid msgId=%s", res.MsgID)
			}
		case "!sticker":
			res, err := client.Message.SendSticker(ctx, zalo.SendStickerReq{
				ToUID:     targetUID,
				StickerID: 18009,
				CateID:    10130,
				Type:      7,
			})
			if err != nil {
				log.Printf("[bot] send !sticker error: %v", err)
			} else {
				log.Printf("[bot] sent sticker (msgId=%s)", res.MsgID)
			}
		case "!card":
			res, err := client.Message.SendContact(ctx, zalo.SendContactReq{
				ToUID:      targetUID,
				ContactUID: client.SelfID(),
			})
			if err != nil {
				log.Printf("[bot] send !card error: %v", err)
			} else {
				log.Printf("[bot] sent contact card (msgId=%s)", res.MsgID)
			}
		case "!forward":
			_, err := client.Message.Forward(ctx, zalo.ForwardReq{
				ToUID:   targetUID,
				MsgType: 8,
				MsgInfo: `{"message":"[Bot] Tin nhắn chuyển tiếp (Forward)!"}`,
			})
			if err != nil {
				log.Printf("[bot] send !forward error: %v", err)
			} else {
				log.Printf("[bot] forwarded text to %s", targetUID)
			}
		case "!img":
			pngBytes, err := generateBotPNG(320, 180)
			if err != nil {
				log.Printf("[bot] generate PNG error: %v", err)
				return
			}
			res, err := client.File.SendPhoto(ctx, zalo.SendPhotoReq{
				TargetID: targetUID,
				FileName: "bot-photo.png",
				Content:  pngBytes,
				Width:    320,
				Height:   180,
				Caption:  "[Bot] Hình ảnh tạo sẵn",
			})
			if err != nil {
				log.Printf("[bot] send !img error: %v", err)
			} else {
				log.Printf("[bot] sent photo (msgId=%s)", res.MsgID)
			}
		case "!audio":
			wavBytes := generateBotWAV(2)
			raw, err := client.File.UploadAsyncChunk(ctx, zalo.UploadChunkReq{
				TargetID: targetUID,
				FileName: "bot-audio.wav",
				Content:  wavBytes,
			})
			if err != nil {
				log.Printf("[bot] upload !audio error: %v", err)
				return
			}
			var up struct {
				FileID model.ID `json:"fileId"`
				URL    string   `json:"url"`
			}
			_ = json.Unmarshal(raw, &up)
			res, err := client.File.SendAsyncFile(ctx, zalo.SendFileReq{
				TargetID: targetUID,
				FileID:   up.FileID.String(),
				FileURL:  up.URL,
				FileName: "bot-audio.wav",
				FileSize: int64(len(wavBytes)),
				Checksum: zalo.FileMD5Checksum(wavBytes),
				Ext:      "wav",
				FType:    1,
			})
			if err != nil {
				log.Printf("[bot] send !audio error: %v", err)
			} else {
				log.Printf("[bot] sent audio file (msgId=%s)", res.MsgID)
			}
		case "!voice":
			mp3Bytes := generateBotMP3()
			res, err := client.File.SendVoice(ctx, zalo.SendVoiceReq{
				TargetID: targetUID,
				FileName: "voice.aac",
				Content:  mp3Bytes,
			})
			if err != nil {
				log.Printf("[bot] send !voice error: %v", err)
			} else {
				log.Printf("[bot] sent voice message (msgId=%s)", res.MsgID)
			}
		case "!call", "!videocall", "!videocall2":
			go func() {
				isVid := text != "!call"
				playlist := callPlaylist()
				if text == "!videocall2" {
					playlist = callPlaylistDir("16x9")
				}
				if len(playlist) == 0 {
					log.Printf("[bot] %s: no media found (set ZALO_CALL_MEDIA or put mp4 files in assets/)", text)
					_, _ = client.Message.SendText(ctx, zalo.SendTextReq{
						ToUID: targetUID,
						Text:  "Bot chưa có file media. Đặt ZALO_CALL_MEDIA=<mp4;mp4> hoặc để file mp4 vào cmd/examples/simple-bot/assets.",
					})
					return
				}
				sess, err := client.Call.DialMediaCall(ctx, zalo.MediaCallConfig{
					CalleeID:    targetUID,
					IsVideo:     isVid,
					Playlist:    playlist,
					VideoAspect: "auto",
					LoopMedia:   true,
					OnLog: func(tag string, msg string) {
						log.Printf("[call:%s] %s", tag, msg)
					},
				})
				if err != nil {
					log.Printf("[bot] DialMediaCall(%s) error: %v", text, err)
					return
				}
				log.Printf("[bot] Pure-Go call ringing %s (callId=%d video=%v)", targetUID, sess.CallID(), isVid)
				select {
				case <-sess.Answered():
					log.Printf("[bot] Call answered (callId=%d), streaming playlist (%d items) until hangup or 30m...", sess.CallID(), len(playlist))
					select {
					case <-sess.Done():
					case <-time.After(30 * time.Minute):
					}
				case <-sess.Done():
				case <-time.After(45 * time.Second):
				}
				_ = sess.Close()
			}()
		}
	})

	client.Handle.On(func(ctx context.Context, m event.GroupMessage) {
		text := strings.TrimSpace(m.Content)
		log.Printf("[msg group] group=%s from=%s self=%t type=%s text=%q", m.GroupID, m.UIDFrom, m.IsSelf, m.MsgType, text)
		switch text {
		case "!id":
			res, err := client.Group.SendText(ctx, zalo.GroupTextReq{
				GroupID: m.GroupID,
				Text:    "Group ID: " + m.GroupID.String(),
			})
			if err != nil {
				log.Printf("[bot] group !id reply error: %v", err)
			} else {
				log.Printf("[bot] replied group !id (msgId=%s)", res.MsgID)
			}
		case "!ping":
			startSend := time.Now()
			cliTS, _ := strconv.ParseInt(m.CliMsgID, 10, 64)
			var inboundClient int64 = -1
			if cliTS > 1000000000000 {
				inboundClient = startSend.UnixMilli() - cliTS
			}
			serverDiff := startSend.UnixMilli() - m.TimestampMS
			if inboundClient < 0 || inboundClient > 60000 {
				inboundClient = serverDiff
			}
			if inboundClient <= 0 {
				inboundClient = 1
			}
			latencyText := fmt.Sprintf("pong! 🏓 %dms", inboundClient)
			res, err := client.Group.SendText(ctx, zalo.GroupTextReq{
				GroupID: m.GroupID,
				Text:    latencyText,
			})
			roundTrip := time.Since(startSend).Milliseconds()
			if err != nil {
				log.Printf("[bot] group !ping reply error: %v", err)
			} else {
				log.Printf("[bot] replied group %s (msgId=%s, cliDiff=%dms, srvDiff=%dms, apiRTT=%dms)", latencyText, res.MsgID, inboundClient, serverDiff, roundTrip)
			}
		}
	})

	client.Handle.On(func(_ context.Context, t event.Typing) {
		log.Printf("[typing] uid=%s group=%s isGroup=%t", t.UID, t.GroupID, t.IsGroup)
	})

	client.Handle.On(func(_ context.Context, r event.Reaction) {
		log.Printf("[reaction] msgId=%s icon=%s", r.MsgID, r.Icon)
	})

	client.Handle.On(func(_ context.Context, err error) {
		log.Printf("[zalo-error] %v", err)
	})

	if err := client.Listen(ctx); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}

func generateBotPNG(width, height int) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	seed := uint8(time.Now().UnixNano() & 0xff)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r := uint8((x*255)/width) ^ seed
			g := uint8((y * 255) / height)
			b := uint8(((x + y) * 255) / (width + height))
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func generateBotWAV(durationSec int) []byte {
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
		sample := int16(math.Sin(2*math.Pi*440.0*t) * 14000)
		_ = binary.Write(&buf, binary.LittleEndian, sample)
	}
	return buf.Bytes()
}

func generateBotMP3() []byte {
	frameHeader := []byte{0xff, 0xfb, 0x90, 0x64}
	frame := make([]byte, 417)
	copy(frame, frameHeader)
	for i := 4; i < len(frame); i++ {
		frame[i] = byte((i * 37) & 0xff)
	}
	var buf bytes.Buffer
	for i := 0; i < 40; i++ {
		buf.Write(frame)
	}
	return buf.Bytes()
}

func callPlaylist() []string {
	if env := os.Getenv("ZALO_CALL_MEDIA"); env != "" {
		var out []string
		for _, p := range filepath.SplitList(env) {
			if p = strings.TrimSpace(p); p == "" {
				continue
			}
			if _, err := os.Stat(p); err == nil {
				out = append(out, p)
			}
		}
		return out
	}
	return callPlaylistDir("")
}

func callPlaylistDir(sub string) []string {
	for _, dir := range []string{"assets", filepath.Join("cmd", "examples", "simple-bot", "assets")} {
		files, _ := filepath.Glob(filepath.Join(dir, sub, "*.mp4"))
		if len(files) > 0 {
			sort.Strings(files)
			return files
		}
	}
	return nil
}
