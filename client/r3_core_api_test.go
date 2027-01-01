package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/internal/httpclient"
	"github.com/kami2k1/zalo-api/internal/ws"
	"github.com/kami2k1/zalo-api/model"
)

func TestR3ServerInfoMyDocumentsAndRawUIN(t *testing.T) {
	cases := []struct {
		name           string
		serverInfoJSON string
		wantNewIcon    bool
		wantVI         string
		wantEN         string
		wantLegacyVI   string
		wantLegacyEN   string
	}{
		{
			name: "live int=1 and map names",
			serverInfoJSON: `{
				"error_code": 0,
				"data": {
					"my_document_new_icon": 1,
					"send2me_name": {"EN": "My Documents", "VI": "My Documents", "MY": "My Documents"},
					"send2me_legacyName": {"EN": "My Cloud", "VI": "Cloud của tôi", "MY": "My Cloud"}
				}
			}`,
			wantNewIcon:  true,
			wantVI:       "My Documents",
			wantEN:       "My Documents",
			wantLegacyVI: "Cloud của tôi",
			wantLegacyEN: "My Cloud",
		},
		{
			name: "bool=false without send2me_name falls back to legacyName",
			serverInfoJSON: `{
				"error_code": 0,
				"data": {
					"my_document_new_icon": false,
					"send2me_legacyName": {"EN": "My Cloud", "VI": "Cloud của tôi"}
				}
			}`,
			wantNewIcon:  false,
			wantVI:       "Cloud của tôi",
			wantEN:       "My Cloud",
			wantLegacyVI: "Cloud của tôi",
			wantLegacyEN: "My Cloud",
		},
		{
			name: "bool=true with plain string send2me_name",
			serverInfoJSON: `{
				"error_code": 0,
				"data": {
					"my_document_new_icon": true,
					"send2me_name": "My Docs Custom",
					"send2me_legacyName": "{\"EN\":\"Old Cloud\",\"VI\":\"Cloud cũ\"}"
				}
			}`,
			wantNewIcon:  true,
			wantVI:       "My Docs Custom",
			wantEN:       "My Docs Custom",
			wantLegacyVI: "Cloud cũ",
			wantLegacyEN: "Old Cloud",
		},
		{
			name: "int=0 without names falls back to My Documents",
			serverInfoJSON: `{
				"error_code": 0,
				"data": {
					"my_document_new_icon": 0
				}
			}`,
			wantNewIcon:  false,
			wantVI:       "My Documents",
			wantEN:       "My Documents",
			wantLegacyVI: "Cloud của tôi",
			wantLegacyEN: "My Cloud",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/login/getServerInfo" {
					fmt.Fprint(w, tc.serverInfoJSON)
					return
				}
				http.NotFound(w, r)
			}))
			defer srv.Close()

			c, err := NewClient(Config{AuthDomain: srv.URL, HTTPClient: srv.Client()})
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			if _, err := c.Auth.GetServerInfo(t.Context()); err != nil {
				t.Fatalf("GetServerInfo: %v", err)
			}
			if got := c.UseMyDocumentIcon(); got != tc.wantNewIcon {
				t.Errorf("UseMyDocumentIcon() = %v, want %v", got, tc.wantNewIcon)
			}
			if got := c.Send2MeDisplayName("vi"); got != tc.wantVI {
				t.Errorf("Send2MeDisplayName(vi) = %q, want %q", got, tc.wantVI)
			}
			if got := c.Send2MeDisplayName("en-US"); got != tc.wantEN {
				t.Errorf("Send2MeDisplayName(en-US) = %q, want %q", got, tc.wantEN)
			}
			if got := c.Send2MeLegacyDisplayName("vi"); got != tc.wantLegacyVI {
				t.Errorf("Send2MeLegacyDisplayName(vi) = %q, want %q", got, tc.wantLegacyVI)
			}
			if got := c.Send2MeLegacyDisplayName("en"); got != tc.wantLegacyEN {
				t.Errorf("Send2MeLegacyDisplayName(en) = %q, want %q", got, tc.wantLegacyEN)
			}
		})
	}

	// Verify session snapshot persistence preserves RawUIN, MyDocumentNewIcon, Send2MeName, and Send2MeLegacyName.
	sessPath := filepath.Join(t.TempDir(), "session.json")
	snap := SessionSnapshot{
		Version:              1,
		SelfID:               "85577000111222333",
		RawUIN:               "407430987",
		Send2MeID:            "999888777",
		MyDocumentNewIcon:    true,
		MyDocumentNewIconSet: true,
		Send2MeName:          map[string]string{"VI": "My Documents", "EN": "My Documents"},
		Send2MeLegacyName:    map[string]string{"VI": "Cloud của tôi", "EN": "My Cloud"},
		DecryptKey:           serviceTestSessionKey,
		Cookies:              []httpclient.StoredCookie{{Name: "zpw_sek", Value: "tok", Domain: ".zalo.me", Path: "/"}},
	}
	if err := writeSessionSnapshot(sessPath, snap); err != nil {
		t.Fatal(err)
	}
	c, err := NewClient(Config{SessionFile: sessPath})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if c.SelfID() != "85577000111222333" || c.UIN() != "407430987" || !c.UseMyDocumentIcon() {
		t.Fatalf("restored identity mismatch: self=%s uin=%s icon=%v", c.SelfID(), c.UIN(), c.UseMyDocumentIcon())
	}
	names, legacy := c.Send2MeNames()
	names["VI"] = "mutated"
	if c.Send2MeDisplayName("vi") != "My Documents" {
		t.Fatalf("Send2MeNames did not return defensive copy")
	}
	if legacy["VI"] != "Cloud của tôi" {
		t.Fatalf("Send2MeLegacyName = %#v", legacy)
	}
}

func TestR3SyncV2WireExactPayloadsDownloadAndControlForwarding(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	// 1. Live TLS WebSocket verifying typed RequestSyncV2Message (590), WakeUpMobileSync (592), DisposeSyncV2Session (591).
	type capturedWS struct {
		cmd  uint16
		body map[string]any
	}
	var mu sync.Mutex
	var gotWS []capturedWS
	wsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{"chat.zalo.me"}})
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.CloseNow()
		send := func(cmd uint16, body string) error {
			return conn.Write(ctx, websocket.MessageBinary, ws.EncodeFrame(ws.Frame{Version: 1, Cmd: cmd, Body: []byte(body)}))
		}
		if err := send(ws.CmdAuthen, `{"key":"MDEyMzQ1Njc4OWFiY2RlZg==","data":{"error_code":0,"data":{}}}`); err != nil {
			return
		}
		for {
			_, raw, err := conn.Read(ctx)
			if err != nil {
				return
			}
			f, err := ws.DecodeFrame(raw)
			if err != nil {
				return
			}
			if f.Cmd == ws.CmdPing {
				continue
			}
			var body map[string]any
			_ = json.Unmarshal(f.Body, &body)
			mu.Lock()
			gotWS = append(gotWS, capturedWS{cmd: f.Cmd, body: body})
			mu.Unlock()
			id := fieldString(f.Body, "reqId")
			_ = send(f.Cmd, fmt.Sprintf(`{"error_code":0,"data":{"reqId":%q,"data":{"ok":true}}}`, id))
		}
	}))
	defer wsSrv.Close()

	// 2. Authenticated download server verifying cookie jar + size cap.
	var dlCookie string
	var dlUA string
	dlSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dlCookie = r.Header.Get("Cookie")
		dlUA = r.Header.Get("User-Agent")
		switch r.URL.Path {
		case "/sync-batch.bin":
			_, _ = w.Write([]byte("ZSTD-CIPHERTEXT-BYTES"))
		case "/huge.bin":
			_, _ = w.Write([]byte("0123456789ABCDEF"))
		default:
			http.Error(w, "denied", http.StatusForbidden)
		}
	}))
	defer dlSrv.Close()

	c, err := NewClient(Config{HTTPClient: wsSrv.Client(), HandlerWorkers: 1, DeviceName: "Workstation-PC"})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.registry.RestoreServiceMap([]string{"wss" + strings.TrimPrefix(wsSrv.URL, "https")}, nil)
	c.authenticated = true

	// Seed session cookie for dlSrv host.
	_ = c.jar.Import([]httpclient.StoredCookie{{
		Name:   "zpw_sek",
		Value:  "secret-session-cookie",
		URL:    dlSrv.URL,
		Domain: strings.Split(strings.TrimPrefix(dlSrv.URL, "http://"), ":")[0],
		Path:   "/",
	}})

	connected := make(chan struct{}, 1)
	c.Handle.OnConnected(func(context.Context, event.Connected) { connected <- struct{}{} })
	listenDone := make(chan error, 1)
	go func() { listenDone <- c.Listen(ctx) }()
	select {
	case <-connected:
	case err := <-listenDone:
		t.Fatalf("Listen error: %v", err)
	case <-ctx.Done():
		t.Fatal("WS connect timeout")
	}

	_, err = c.Cloud.RequestSyncV2Message(ctx, SyncV2Request{
		SyncID: "abc123def456",
		EK:     "base64-ephemeral-pub",
		IK:     "base64-identity-pub",
		Req: &SyncV2BatchReq{
			Type:     "message",
			Priority: 1,
			Queries:  []SyncV2Query{{Partition: "default", From: 0, To: 9007199254740991, Limit: 200}},
		},
	})
	if err != nil {
		t.Fatalf("RequestSyncV2Message: %v", err)
	}
	if _, err := c.Cloud.WakeUpMobileSync(ctx, "abc123def456", 0); err != nil {
		t.Fatalf("WakeUpMobileSync: %v", err)
	}
	if _, err := c.Cloud.DisposeSyncV2Session(ctx, "abc123def456", 0, 1); err != nil {
		t.Fatalf("DisposeSyncV2Session: %v", err)
	}

	cancel()
	if err := <-listenDone; err != nil && !errors.Is(err, context.Canceled) {
		t.Fatalf("Listen exit: %v", err)
	}

	mu.Lock()
	if len(gotWS) != 3 {
		t.Fatalf("captured %d WS frames, want 3: %+v", len(gotWS), gotWS)
	}
	// Verify cmd 590 exact fields (Real Zalo PC SCpg: syncType=0 SyncFull, toDevice=0 Mobile).
	if gotWS[0].cmd != ws.CmdSyncMessageRequest {
		t.Fatalf("gotWS[0].cmd = %d, want 590", gotWS[0].cmd)
	}
	d590 := gotWS[0].body["data"].(map[string]any)
	if d590["syncId"] != "abc123def456" || d590["ek"] != "base64-ephemeral-pub" || d590["ik"] != "base64-identity-pub" ||
		d590["syncType"] != float64(SyncV2TypeFull) || d590["toDevice"] != float64(SyncV2DeviceMobile) || d590["deviceName"] != "Workstation-PC" ||
		d590["ver"] != float64(1) || d590["ussidx"] != float64(0) {
		t.Errorf("cmd 590 data mismatch: %#v", d590)
	}
	reqObj := d590["req"].(map[string]any)
	if reqObj["batchSize"] != float64(2000) || reqObj["type"] != "message" {
		t.Errorf("cmd 590 req mismatch: %#v", reqObj)
	}
	// Verify cmd 592 exact fields ({syncId, toDevice: 0}).
	if gotWS[1].cmd != ws.CmdSyncMessageMobileWakeUp || gotWS[1].body["syncId"] != "abc123def456" || gotWS[1].body["toDevice"] != float64(SyncV2DeviceMobile) {
		t.Errorf("cmd 592 mismatch: %#v", gotWS[1])
	}
	// Verify cmd 591 exact fields ({data: {syncId, toDevice: 0, reason: 1}}).
	d591 := gotWS[2].body["data"].(map[string]any)
	if gotWS[2].cmd != ws.CmdSyncMessageAckDelete || d591["syncId"] != "abc123def456" || d591["toDevice"] != float64(SyncV2DeviceMobile) || d591["reason"] != float64(1) {
		t.Errorf("cmd 591 mismatch: %#v", gotWS[2])
	}
	mu.Unlock()

	// Verify Cloud.DownloadAuthenticated attaches cookies & enforces maxBytes & rejects HTTP errors.
	dlClient, err := NewClient(Config{HTTPClient: dlSrv.Client()})
	if err != nil {
		t.Fatal(err)
	}
	defer dlClient.Close()
	_ = dlClient.jar.Import([]httpclient.StoredCookie{{
		Name:   "zpw_sek",
		Value:  "secret-session-cookie",
		URL:    dlSrv.URL,
		Domain: strings.Split(strings.TrimPrefix(dlSrv.URL, "http://"), ":")[0],
		Path:   "/",
	}})
	gotBytes, err := dlClient.Cloud.DownloadAuthenticated(t.Context(), dlSrv.URL+"/sync-batch.bin", 1024)
	if err != nil {
		t.Fatalf("DownloadAuthenticated: %v", err)
	}
	if string(gotBytes) != "ZSTD-CIPHERTEXT-BYTES" {
		t.Errorf("downloaded bytes = %q", string(gotBytes))
	}
	if !strings.Contains(dlCookie, "zpw_sek=secret-session-cookie") || !strings.HasPrefix(dlUA, "ZaloPC-") {
		t.Errorf("download headers mismatch: cookie=%q ua=%q", dlCookie, dlUA)
	}
	if _, err := dlClient.Cloud.DownloadAuthenticated(t.Context(), dlSrv.URL+"/huge.bin", 8); err == nil {
		t.Fatalf("expected error when exceeding maxBytes")
	}
	if _, err := dlClient.Cloud.DownloadAuthenticated(t.Context(), dlSrv.URL+"/forbidden", 1024); err == nil {
		t.Fatalf("expected error on HTTP 403")
	}

	// Verify dispatchControlItem forwards ALL syncmsgmb, transfer_sync2, transfer_msg, backup_pc2mb intact.
	syncCh := make(chan event.SyncState, 8)
	doneCh := make(chan struct{}, 1)
	c.Handle.OnSyncState(func(_ context.Context, ev event.SyncState) { syncCh <- ev })
	c.Handle.OnConnected(func(context.Context, event.Connected) { doneCh <- struct{}{} })

	c.handleSocketFrame(ws.Frame{Cmd: 601}, []byte(`{
		"controls": [
			{"content": {"act_type": "syncmsgmb", "act": "syncmsg_info", "data": {"uid": "407430987", "public_key": "PUBKEY_DER", "url": "https://cdn.zaloapp.com/v1.zdb", "checksum_code": "deadbeef", "db_info": "{\"db_format\":1}"}}},
			{"content": {"act_type": "transfer_sync2", "act": "upload_batch", "data": "{\"syncId\":\"s2\",\"idx\":0,\"isLast\":false,\"batchType\":\"MetadataEmbedded\",\"msgUrl\":\"https://cdn.zaloapp.com/v2.bin\",\"scopes\":[{\"partition\":\"p0\",\"from\":0,\"to\":100}]}"}},
			{"content": {"act_type": "transfer_msg", "act": "transfer_progress", "data": {"progress": 50}}},
			{"content": {"act_type": "backup_pc2mb", "act": "backup_ready", "data": {"sessionId": "bk1"}}}
		]
	}`))
	_ = c.Handle.Dispatch(t.Context(), event.Connected{})
	select {
	case <-doneCh:
	case <-time.After(2 * time.Second):
		t.Fatal("dispatch barrier timeout")
	}

	var events []event.SyncState
	for len(syncCh) > 0 {
		events = append(events, <-syncCh)
	}
	if len(events) != 4 {
		t.Fatalf("got %d SyncState events, want 4: %+v", len(events), events)
	}
	info, err := events[0].DecodeSyncMsgInfo()
	if err != nil || info.UID != "407430987" || info.PublicKey != "PUBKEY_DER" || info.URL != "https://cdn.zaloapp.com/v1.zdb" {
		t.Errorf("syncmsgmb/syncmsg_info decode mismatch: %+v err=%v", info, err)
	}
	batch, err := events[1].DecodeUploadBatch()
	if err != nil || batch.SyncID != "s2" || batch.MsgURL != "https://cdn.zaloapp.com/v2.bin" || batch.BatchType != "MetadataEmbedded" || len(batch.Scopes) != 1 {
		t.Errorf("transfer_sync2/upload_batch decode mismatch: %+v err=%v", batch, err)
	}
	if events[2].ActType != "transfer_msg" || events[3].ActType != "backup_pc2mb" {
		t.Errorf("unexpected act_types: %q %q", events[2].ActType, events[3].ActType)
	}
}

func TestR3StickerMetadataAndTypedDecoders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/message/sticker/sticker_detail":
			fmt.Fprint(w, `{"error_code":0,"data":{"id":101,"cateId":42,"type":2,"text":"haha","uri":"u","fkey":3,"status":0,"stickerUrl":"https://cdn/thumb.png","stickerSpriteUrl":"https://cdn/sprite.png","stickerWebpUrl":"https://cdn/thumb.webp","stickerGifUrl":"https://cdn/anim.gif","totalFrames":"16","duration":"120","ext":"2","effectId":7,"checksum":"abc123","version":"4","source":1,"fss":"f1","fssInfo":"fi1"}}`)
		case "/api/message/sticker/category/detail":
			fmt.Fprint(w, `{"error_code":0,"data":{"id":42,"name":"Baby Wazu","desc":"Cute pack","totalImage":"24","iconUrl":"https://cdn/icon.png","thumbImg":"https://cdn/thumb.png","source":0,"status":1,"type":2,"version":5,"isHidden":true}}`)
		case "/api/message/sticker/category/sticker_detail":
			fmt.Fprint(w, `{"error_code":0,"data":[{"id":101,"cateId":42,"totalFrames":12,"duration":200,"ext":0,"stickerSpriteUrl":"https://cdn/s1.png"},{"id":102,"catId":42,"totalFrames":8,"duration":150,"ext":2,"stickerWebpUrl":"https://cdn/s2.webp","stickerGifUrl":"https://cdn/s2.gif"}]}`)
		case "/api/message/sticker/personalized/list":
			fmt.Fprint(w, `{"error_code":0,"data":{"version":9,"cateIds":[42,"43"],"removeSticker":[999,"1000"]}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := newServiceTestClient(t, srv.URL)
	defer c.Close()

	item, err := c.Sticker.GetDetailItem(t.Context(), 101)
	if err != nil {
		t.Fatalf("GetDetailItem: %v", err)
	}
	if item.ID != 101 || item.CateID != 42 || item.TotalFrames != 16 || item.Duration != 120 ||
		item.Ext != model.StickerExtWEBP || item.EffectID != 7 || item.Checksum != "abc123" ||
		item.Version != 4 || item.Source != model.StickerSourceTenor || item.StickerGifURL != "https://cdn/anim.gif" ||
		item.Fss != "f1" || item.FssInfo != "fi1" {
		t.Fatalf("StickerItem metadata mismatch: %+v", item)
	}

	cat, err := c.Sticker.GetCategoryInfo(t.Context(), 42)
	if err != nil {
		t.Fatalf("GetCategoryInfo: %v", err)
	}
	if cat.ID != 42 || cat.Name != "Baby Wazu" || cat.TotalImage != 24 || cat.IconURL != "https://cdn/icon.png" ||
		cat.Status != 1 || cat.Type != 2 || cat.Version != 5 || cat.IsHidden != 1 {
		t.Fatalf("StickerCategory metadata mismatch: %+v", cat)
	}

	items, err := c.Sticker.GetCategoryStickers(t.Context(), 42)
	if err != nil || len(items) != 2 {
		t.Fatalf("GetCategoryStickers = %d err=%v", len(items), err)
	}
	if items[0].TotalFrames != 12 || items[1].CateID != 42 || items[1].StickerGifURL != "https://cdn/s2.gif" {
		t.Fatalf("category stickers mismatch: %+v", items)
	}

	pers, err := c.Sticker.GetPersonalized(t.Context())
	if err != nil {
		t.Fatalf("GetPersonalized: %v", err)
	}
	if pers.Version != 9 || !slices.Equal(pers.CateIDs, []int{42, 43}) || !slices.Equal(pers.RemoveSticker, []int{999, 1000}) {
		t.Fatalf("PersonalizedStickers mismatch: %+v", pers)
	}
}

func TestR3CallWireLowercaseNormalizationRingRingAndCameraOffAccept(t *testing.T) {
	type callReq struct {
		path    string
		payload map[string]any
	}
	var mu sync.Mutex
	var calls []callReq
	var ringCount atomic.Int32
	confDone := make(chan map[string]any, 2)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decrypt %s: %v", r.URL.Path, err)
			return
		}
		mu.Lock()
		calls = append(calls, callReq{path: r.URL.Path, payload: p})
		mu.Unlock()
		switch r.URL.Path {
		case "/api/voicecall/ringring":
			ringCount.Add(1)
		case "/api/voicecall/conf":
			select {
			case confDone <- p:
			default:
			}
		}
		fmt.Fprint(w, `{"error_code":0,"data":{"ok":true}}`)
	}))
	defer srv.Close()

	c := newServiceTestClient(t, srv.URL)
	defer c.Close()

	// 1. Group call endpoints 12097/12098/12043/12044 normalize camelCase -> lowercase without mutating caller map.
	camelPayload := map[string]any{
		"callId":     555,
		"hostCall":   111,
		"userId":     222,
		"callState":  3,
		"audioState": 1,
		"videoState": 0,
	}
	origCopy := reflect.ValueOf(camelPayload).Interface()
	_, err := c.Call.GroupCallPing(t.Context(), camelPayload)
	if err != nil {
		t.Fatalf("GroupCallPing: %v", err)
	}
	_, err = c.Call.GroupCallBroadcast(t.Context(), camelPayload)
	if err != nil {
		t.Fatalf("GroupCallBroadcast: %v", err)
	}
	_, err = c.Call.GroupCallJoin(t.Context(), camelPayload)
	if err != nil {
		t.Fatalf("GroupCallJoin: %v", err)
	}
	_, err = c.Call.GroupCallShareScreen(t.Context(), camelPayload)
	if err != nil {
		t.Fatalf("GroupCallShareScreen: %v", err)
	}
	if _, stillCamel := camelPayload["callState"]; !stillCamel || origCopy == nil {
		t.Errorf("caller map was mutated: %#v", camelPayload)
	}
	mu.Lock()
	if len(calls) != 4 {
		t.Fatalf("expected 4 group call requests, got %d", len(calls))
	}
	for i, wantPath := range []string{"/api/voicecall/group/ping", "/api/voicecall/group/broadcast", "/api/voicecall/group/join", "/api/voicecall/group/sharescreen"} {
		if calls[i].path != wantPath {
			t.Errorf("calls[%d].path = %q, want %q", i, calls[i].path, wantPath)
		}
		p := calls[i].payload
		if p["callstate"] != float64(3) || p["audiostate"] != float64(1) || p["videostate"] != float64(0) {
			t.Errorf("calls[%d] missing lowercase state keys: %#v", i, p)
		}
		if _, leaked := p["callState"]; leaked {
			t.Errorf("calls[%d] leaked camelCase callState: %#v", i, p)
		}
		if _, leaked := p["audioState"]; leaked {
			t.Errorf("calls[%d] leaked camelCase audioState: %#v", i, p)
		}
		if _, leaked := p["videoState"]; leaked {
			t.Errorf("calls[%d] leaked camelCase videoState: %#v", i, p)
		}
	}
	calls = nil
	mu.Unlock()

	// 2. ParseIncomingCall stale offer cutoff is 60s (matches pretty.js:354079).
	staleTS := time.Now().Add(-65 * time.Second).UnixMilli()
	staleSig := event.CallSignal{
		Action: "request",
		Data:   json.RawMessage(fmt.Sprintf(`{"callId":700,"uidN":"100","uidFrom":100,"uidTo":200,"ts":%d}`, staleTS)),
	}
	if _, err := ParseIncomingCall(staleSig); err == nil {
		t.Fatalf("expected 65s-old incoming call to be rejected (>60s)")
	}
	freshTS := time.Now().Add(-30 * time.Second).UnixMilli()
	freshSig := event.CallSignal{
		Action: "request",
		Data:   json.RawMessage(fmt.Sprintf(`{"callId":701,"uidN":"100","uidFrom":100,"uidTo":200,"callType":1,"ts":%d}`, freshTS)),
	}
	parsedFresh, err := ParseIncomingCall(freshSig)
	if err != nil || !parsedFresh.IsVideo {
		t.Fatalf("expected 30s-old video call to parse cleanly, got %+v err=%v", parsedFresh, err)
	}

	// 3. NotifyIncomingRinging sends 407 immediately on ringing, is idempotent, and AcceptMediaCall does NOT duplicate 407,
	//    while StartCameraPaused=true keeps video session active and sends 12006 conf with isOnCam=0!
	udpSrv, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer udpSrv.Close()
	relayAddr := udpSrv.LocalAddr().String()
	// Minimal mock ZRTP relay probe responder: echo packet back with token.
	go func() {
		buf := make([]byte, 2048)
		for {
			n, addr, rerr := udpSrv.ReadFromUDP(buf)
			if rerr != nil {
				return
			}
			if n > 0 {
				_, _ = udpSrv.WriteToUDP(buf[:n], addr)
			}
		}
	}()

	ic := &IncomingCall{
		CallID:    8881,
		CallerID:  "9001",
		CallerU32: 9001,
		SelfU32:   1000,
		IsVideo:   true,
		Session:   "sess-video-cam-off",
		Servers:   []zrtpRelayServer{{RTP: relayAddr, RTCP: relayAddr}},
	}
	if err := c.Call.NotifyIncomingRinging(t.Context(), ic); err != nil {
		t.Fatalf("NotifyIncomingRinging: %v", err)
	}
	// Second call is a no-op (idempotent).
	if err := c.Call.NotifyIncomingRinging(t.Context(), ic); err != nil {
		t.Fatalf("NotifyIncomingRinging second call: %v", err)
	}
	if ringCount.Load() != 1 {
		t.Fatalf("ringring count after NotifyIncomingRinging = %d, want 1", ringCount.Load())
	}

	// Accept video call with StartCameraPaused=true ("Trả lời không mở camera") using a copied struct (like zalo-go does).
	icCopy := *ic
	sess, err := c.Call.AcceptMediaCall(t.Context(), &icCopy, MediaCallConfig{
		StartCameraPaused: true,
	})
	if err != nil {
		t.Fatalf("AcceptMediaCall: %v", err)
	}
	defer sess.Close()

	if ringCount.Load() != 1 {
		t.Fatalf("AcceptMediaCall sent duplicate 407 ringring! count=%d, want 1", ringCount.Load())
	}
	if !sess.isVideoSession() {
		t.Errorf("expected video session to stay active when StartCameraPaused=true")
	}
	if sess.VideoEnabled() {
		t.Errorf("expected local camera TX VideoEnabled()=false when StartCameraPaused=true")
	}
	select {
	case confPayload := <-confDone:
		if confPayload["isOnCam"] != float64(0) {
			t.Errorf("12006 /api/voicecall/conf isOnCam = %#v, want 0", confPayload["isOnCam"])
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for 12006 /api/voicecall/conf with isOnCam=0")
	}
	// Verify Answer (402) still negotiated video (subCommand=3 and video in extendData).
	mu.Lock()
	var answerPayload map[string]any
	for _, call := range calls {
		if call.path == "/api/voicecall/answer" {
			answerPayload = call.payload
		}
	}
	mu.Unlock()
	if answerPayload == nil || answerPayload["subCommand"] != float64(3) {
		t.Fatalf("expected video Answer payload with subCommand=3, got %#v", answerPayload)
	}
	// Turning camera ON later works cleanly.
	sess.SetVideoEnabled(true)
	if !sess.VideoEnabled() {
		t.Errorf("expected VideoEnabled()=true after SetVideoEnabled(true)")
	}
	// Native desktop owns both the initial and subsequent conf updates.
	// The legacy delayed conf must never race its first camera-off click.
	_ = sess.Close()
	icCopy.CallID++
	icCopy.RingRingSent = true
	managed, err := c.Call.AcceptMediaCall(t.Context(), &icCopy, MediaCallConfig{ExternalMediaState: true})
	if err != nil {
		t.Fatal(err)
	}
	defer managed.Close()
	managed.SetVideoEnabled(false)
	select {
	case <-confDone:
		t.Fatal("core sent a second independent startup state")
	case <-time.After(400 * time.Millisecond):
	}
	if managed.VideoEnabled() {
		t.Fatal("camera sender resumed during startup")
	}
}

func TestR3GroupLinksPaginationProfilesOAAndURLSafety(t *testing.T) {
	var mu sync.Mutex
	var ginfoLinks []string
	var ginfoPages []int
	var joinLinkSent string
	var phoneSent string
	var parseLinkSent string
	var renewMediaPayload map[string]any
	var convertOAIDsSent []any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decrypt %s: %v", r.URL.Path, err)
			return
		}
		mu.Lock()
		switch r.URL.Path {
		case "/api/group/link/ginfo":
			linkStr, _ := p["link"].(string)
			pageNum := int(p["mpage"].(float64))
			ginfoLinks = append(ginfoLinks, linkStr)
			ginfoPages = append(ginfoPages, pageNum)
			mu.Unlock()
			switch pageNum {
			case 1:
				fmt.Fprint(w, `{"error_code":0,"data":{"groupId":"777","name":"Team Go","desc":"Group desc","totalMember":4,"admins":[{"id":"10","dName":"Admin"}],"currentMems":[{"id":"10","dName":"Admin"},{"id":"11","dName":"Bob"}],"hasMoreMember":1,"oaInfo":{"id":"500","name":"OA Corp","isVerified":1}}}`)
			case 2:
				fmt.Fprint(w, `{"error_code":0,"data":{"groupId":"777","currentMems":[{"id":"11","dName":"Bob"},{"id":"12","dName":"Carol"}],"hasMoreMember":true}}`)
			default:
				fmt.Fprint(w, `{"error_code":0,"data":{"groupId":"777","currentMems":[{"id":"13","dName":"Dave"}],"hasMoreMember":0}}`)
			}
			return
		case "/api/group/link/join":
			joinLinkSent, _ = p["link"].(string)
			mu.Unlock()
			if strings.Contains(joinLinkSent, "wait") {
				fmt.Fprint(w, `{"error_code":240,"error_message":"waiting approval"}`)
				return
			}
			if strings.Contains(joinLinkSent, "already") {
				fmt.Fprint(w, `{"error_code":178,"error_message":"already member"}`)
				return
			}
			fmt.Fprint(w, `{"error_code":0,"data":{"ok":true}}`)
			return
		case "/api/friend/profile/get":
			phoneSent, _ = p["phone"].(string)
			mu.Unlock()
			fmt.Fprint(w, `{"error_code":0,"data":{"uid":"55501","display_name":"Nguyen Van A","zalo_name":"Van A","phone_number":"84901234567","is_fr":1,"is_blocked":0,"global_id":"g55501","last_action_time":1700001000}}`)
			return
		case "/api/friend/search/by-user-name":
			mu.Unlock()
			fmt.Fprint(w, `{"error_code":0,"data":{"uid":"55502","user_name":"vana","display_name":"User Snake","zalo_name":"Zalo Snake","is_fr":0,"is_blocked":1}}`)
			return
		case "/api/message/scanurl":
			rawURL, _ := p["url"].(string)
			mu.Unlock()
			if strings.Contains(rawURL, "legacy") {
				fmt.Fprint(w, `{"error_code":0,"data":{"url":"`+rawURL+`","is_safe":true}}`)
				return
			}
			fmt.Fprint(w, `{"error_code":0,"data":{"url":"`+rawURL+`","isSafe":true}}`)
			return
		case "/api/message/parselink":
			parseLinkSent, _ = p["link"].(string)
			mu.Unlock()
			fmt.Fprint(w, `{"error_code":0,"data":{"href":"https://example.com/vi","title":"Tiêu đề","desc":"Mô tả","thumb":"https://example.com/t.jpg","media":{"type":1,"width":800,"height":600}}}`)
			return
		case "/api/message/renewlink":
			renewMediaPayload = p
			mu.Unlock()
			fmt.Fprint(w, `{"error_code":0,"data":{"url":"https://cdn.zaloapp.com/renewed.jpg"}}`)
			return
		case "/api/social/oa/convertid":
			convertOAIDsSent, _ = p["oa_ids"].([]any)
			mu.Unlock()
			fmt.Fprint(w, `{"error_code":0,"data":{"1001":"90001","1002":90002}}`)
			return
		case "/api/social/friend/getprofiles/v2":
			mu.Unlock()
			fmt.Fprint(w, `{"error_code":0,"data":{"changed_profiles":{"90001":{"userId":"90001","displayName":"Zalo Official","zaloName":"Zalo OA","avatar":"https://ava/oa.jpg","cover":"https://cov/oa.jpg","type":5,"oaInfo":{"description":"Official support","appUrl":"https://zalo.me","category":{"label":"Danh mục","value":"Công nghệ"},"website":{"label":"Trang web","value":"https://zalo.me"}},"oa_status":{"blocked":1}}}}}`)
			return
		default:
			mu.Unlock()
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := newServiceTestClient(t, srv.URL)
	defer c.Close()
	c.session.Send2MeID = "999888"

	// 1. Group link normalization + multi-page pagination + admins merge (deduped) + OAInfo.
	if got := NormalizeGroupInviteLink("zalo://zalo.me/g/abc123"); got != "https://zalo.me/g/abc123" {
		t.Errorf("NormalizeGroupInviteLink(zalo://) = %q", got)
	}
	if got := NormalizeGroupInviteLink("https://chat.zalo.me/g/abc123"); got != "https://zalo.me/g/abc123" {
		t.Errorf("NormalizeGroupInviteLink(chat.zalo.me) = %q", got)
	}
	if got := NormalizeGroupInviteLink("fixture"); got != "fixture" {
		t.Errorf("NormalizeGroupInviteLink(fixture) = %q", got)
	}

	ginfo, err := c.Group.GetInfoByLink(t.Context(), "https://chat.zalo.me/g/teamgo", 1)
	if err != nil {
		t.Fatalf("GetInfoByLink: %v", err)
	}
	if !slices.Equal(ginfoPages, []int{1, 2, 3}) {
		t.Errorf("expected pages [1 2 3], got %v", ginfoPages)
	}
	if len(ginfoLinks) != 3 || ginfoLinks[0] != "https://zalo.me/g/teamgo" {
		t.Errorf("expected normalized link https://zalo.me/g/teamgo, got %v", ginfoLinks)
	}
	gotIDs := make([]model.ID, 0, len(ginfo.CurrentMems))
	for _, m := range ginfo.CurrentMems {
		gotIDs = append(gotIDs, m.UID)
	}
	if !slices.Equal(gotIDs, []model.ID{"10", "11", "12", "13"}) {
		t.Errorf("merged deduplicated CurrentMems = %v, want [10 11 12 13]", gotIDs)
	}
	if ginfo.OAInfo == nil || ginfo.OAInfo.ID != "500" || !ginfo.OAInfo.IsVerified {
		t.Errorf("OAInfo mismatch: %+v", ginfo.OAInfo)
	}

	// JoinByLink normalization + error code helpers (240 & 178).
	_, err = c.Group.JoinByLink(t.Context(), "zalo://zalo.me/g/wait1")
	if !IsGroupJoinWaitingApproval(err) || IsGroupJoinAlreadyMember(err) {
		t.Errorf("expected waiting approval (240), got err=%v", err)
	}
	if joinLinkSent != "https://zalo.me/g/wait1" {
		t.Errorf("JoinByLink did not normalize zalo:// -> https://: %q", joinLinkSent)
	}
	_, err = c.Group.JoinByLink(t.Context(), "https://chat.zalo.me/g/already1")
	if !IsGroupJoinAlreadyMember(err) || IsGroupJoinWaitingApproval(err) {
		t.Errorf("expected already member (178), got err=%v", err)
	}

	// 2. Friend.GetProfile VN phone normalization + UserProfile snake_case decoding.
	prof, err := c.Friend.GetProfile(t.Context(), "0901 234 567", 0)
	if err != nil {
		t.Fatalf("Friend.GetProfile: %v", err)
	}
	if phoneSent != "84901234567" {
		t.Errorf("normalized VN phone sent = %q, want 84901234567", phoneSent)
	}
	if prof.UID != "55501" || prof.DisplayName != "Nguyen Van A" || prof.ZaloName != "Van A" ||
		prof.PhoneNumber != "84901234567" || prof.IsFr != 1 || prof.IsBlocked != 0 || prof.GlobalID != "g55501" || prof.LastAction != 1700001000 {
		t.Errorf("snake_case UserProfile mismatch: %+v", prof)
	}
	if got := NormalizeVNPhone("+84-901.234.567"); got != "84901234567" {
		t.Errorf("NormalizeVNPhone(+84) = %q", got)
	}
	if got := NormalizeVNPhone("fixture"); got != "fixture" {
		t.Errorf("NormalizeVNPhone(fixture) = %q", got)
	}

	userByName, err := c.Friend.SearchByUsername(t.Context(), "vana")
	if err != nil {
		t.Fatalf("Friend.SearchByUsername: %v", err)
	}
	if userByName.UID != "55502" || userByName.Username != "vana" || userByName.DisplayName != "User Snake" || userByName.IsBlocked != 1 {
		t.Errorf("SearchByUsername snake_case mismatch: %+v", userByName)
	}

	// 3. URLSafety accepts both camelCase isSafe (12400) and snake_case is_safe.
	safeCamel, err := c.Message.ScanURL(t.Context(), "https://example.com/ok")
	if err != nil || !safeCamel.IsSafe {
		t.Fatalf("ScanURL camelCase isSafe failed: %+v err=%v", safeCamel, err)
	}
	safeSnake, err := c.Message.ScanURL(t.Context(), "https://example.com/legacy")
	if err != nil || !safeSnake.IsSafe {
		t.Fatalf("ScanURL snake_case is_safe failed: %+v err=%v", safeSnake, err)
	}

	// 4. ParseLink URI encoding + LinkCard.Media + RenewLink delegation + RenewMediaLink exact contract.
	card, err := c.Message.ParseLink(t.Context(), "https://example.com/tìm kiếm?q=xin chào#mục")
	if err != nil {
		t.Fatalf("ParseLink: %v", err)
	}
	wantEncoded := "https://example.com/t%C3%ACm%20ki%E1%BA%BFm?q=xin%20ch%C3%A0o#m%E1%BB%A5c"
	if parseLinkSent != wantEncoded {
		t.Errorf("ParseLink encoded URL = %q, want %q", parseLinkSent, wantEncoded)
	}
	if len(card.Media) == 0 || !strings.Contains(string(card.Media), `"width":800`) || card.MediaJSON == "" {
		t.Errorf("LinkCard.Media not populated: media=%s mediaJSON=%q", card.Media, card.MediaJSON)
	}
	// Pre-encoded URL must NOT be double-encoded.
	if _, err := c.Message.RenewLink(t.Context(), wantEncoded); err != nil {
		t.Fatalf("RenewLink (delegated to ParseLink): %v", err)
	}
	if parseLinkSent != wantEncoded {
		t.Errorf("pre-encoded URL was double-encoded: got %q, want %q", parseLinkSent, wantEncoded)
	}

	if _, err := c.Message.RenewMediaLink(t.Context(), RenewMediaLinkReq{
		ToID:            "g4200",
		MsgType:         2,
		MsgInfo:         map[string]any{"oriUrl": "https://old/photo.jpg", "thumbUrl": "https://old/t.jpg"},
		ClientID:        "1700000000123",
		IsE2EE:          false,
		IsPhotoOriginal: true,
	}); err != nil {
		t.Fatalf("RenewMediaLink: %v", err)
	}
	if renewMediaPayload["toId"] != "4200" || renewMediaPayload["isGroup"] != float64(1) || renewMediaPayload["msgType"] != float64(2) {
		t.Errorf("RenewMediaLink payload mismatch: %#v", renewMediaPayload)
	}
	msgInfoStr, _ := renewMediaPayload["msgInfo"].(string)
	if !strings.Contains(msgInfoStr, `"url":"https://old/photo.jpg"`) || !strings.Contains(msgInfoStr, `"isOriginal":1`) {
		t.Errorf("RenewMediaLink msgInfo mismatch: %q", msgInfoStr)
	}

	// 5. Batch Profile.ConvertOAIDs & Profile.GetOAInfo (getprofiles/v2).
	oaMap, err := c.Profile.ConvertOAIDs(t.Context(), []string{"o1001", "1002", "o1001"})
	if err != nil {
		t.Fatalf("ConvertOAIDs: %v", err)
	}
	if len(convertOAIDsSent) != 2 || oaMap["1001"] != "90001" || oaMap["1002"] != "90002" {
		t.Errorf("ConvertOAIDs mismatch: sent=%v got=%v", convertOAIDsSent, oaMap)
	}

	oaProf, err := c.Profile.GetOAInfo(t.Context(), "o90001")
	if err != nil {
		t.Fatalf("GetOAInfo: %v", err)
	}
	// type=5 -> binary "101" -> len>=3 && bits[2]=='1' -> verified OA!
	if oaProf.UID != "90001" || !oaProf.IsVerified() || !oaProf.IsBlocked() || oaProf.IsZaloBot() ||
		oaProf.OAInfo == nil || oaProf.OAInfo.Description != "Official support" || oaProf.OAInfo.Category == nil || oaProf.OAInfo.Category.Value != "Công nghệ" {
		t.Errorf("GetOAInfo mismatch: %+v oaInfo=%+v", oaProf, oaProf.OAInfo)
	}
}

func TestR3PersonalizedStickersLiveWireSchema(t *testing.T) {
	// Live wire shape returned by /api/message/sticker/personalized/list on real Zalo accounts:
	// sticker_cates (int array) + removeSticker (array of {"cate_id":..., "sticker_id":...} objects).
	raw := []byte(`{
		"version": 12,
		"expired_time": 1893456000000,
		"sticker_cates": [10101, 10202, "10303"],
		"removeSticker": [{"cate_id": 10101, "sticker_id": 55001}, {"cate_id": 10202, "sticker_id": "55002"}]
	}`)
	var ps model.PersonalizedStickers
	if err := json.Unmarshal(raw, &ps); err != nil {
		t.Fatalf("unmarshal live PersonalizedStickers: %v", err)
	}
	if ps.Version != 12 || ps.ExpiredTime != 1893456000000 {
		t.Fatalf("version/expired_time mismatch: %+v", ps)
	}
	if len(ps.CateIDs) != 3 || ps.CateIDs[0] != 10101 || ps.CateIDs[1] != 10202 || ps.CateIDs[2] != 10303 {
		t.Fatalf("CateIDs = %v, want [10101 10202 10303]", ps.CateIDs)
	}
	if len(ps.RemoveSticker) != 2 || ps.RemoveSticker[0] != 55001 || ps.RemoveSticker[1] != 55002 {
		t.Fatalf("RemoveSticker = %v, want [55001 55002]", ps.RemoveSticker)
	}
}
