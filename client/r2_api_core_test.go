package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/internal/ws"
	"github.com/kami2k1/zalo-api/model"
)

func TestR2ReceiptsOneOneDeliveredSeenNumericAndOfflineAck(t *testing.T) {
	c, err := NewClient(Config{HandlerWorkers: 1, AutoAckQueue: true})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.session.SelfID = "999"

	var sentMu sync.Mutex
	var sent []sentSocketFrame
	c.sendSocketHook = func(cmd uint16, subCmd uint8, data any) {
		sentMu.Lock()
		defer sentMu.Unlock()
		m, _ := data.(map[string]any)
		sent = append(sent, sentSocketFrame{cmd: cmd, subCmd: subCmd, data: m})
	}

	delCh := make(chan event.Delivered, 16)
	seenCh := make(chan event.Seen, 16)
	doneCh := make(chan struct{}, 1)
	c.Handle.OnDelivered(func(_ context.Context, ev event.Delivered) { delCh <- ev })
	c.Handle.OnSeen(func(_ context.Context, ev event.Seen) { seenCh <- ev })
	c.Handle.OnConnected(func(context.Context, event.Connected) { doneCh <- struct{}{} })

	// 1. Live WS 502: 1-1 delivereds[] without convId, numeric cliMsgId, seen=0 -> Delivered.
	//    Also includes self-echo delivery (must be dropped) + threadId/uidFrom fallbacks + seen=1 promotion.
	c.handleSocketFrame(ws.Frame{Cmd: 502}, []byte(`{
		"delivereds": [
			{"msgId":"100","cliMsgId":999001,"seen":0,"deliveredUids":["peer1"],"ts":"1734567890123"},
			{"msgId":"101","cliMsgId":999002,"seen":0,"deliveredUids":["999"]},
			{"msgId":"102","cliMsgId":"c102","seen":1,"deliveredUids":["peer1"],"receiveAt":1734567899000},
			{"msgId":"103","threadId":"peer3","seen":0},
			{"msgId":"104","uidFrom":"peer4","seen":0}
		],
		"seens": [
			{"idTo":"peer2","msgId":"200","cliMsgId":888001,"receiveAt":"1734567900000"},
			{"idTo":"g777","isGroup":1,"msgId":"201","seenUids":["u1"],"ts":1734567901000}
		]
	}`))

	// 2. Offline ACK queues 518 (1-1) & 519 (group) must BOTH dispatch receipts AND send 557/558 ACKs.
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdOfflineAckOneOne}, []byte(`{
		"delivereds": [
			{"msgId":"300","cliMsgId":3001,"seen":0,"deliveredUids":["peer5"]},
			{"msgId":"301","cliMsgId":3002,"seen":1,"deliveredUids":["peer5"]}
		]
	}`))
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdOfflineAckGroup}, []byte(`{
		"delivereds": [
			{"msgId":"400","groupId":"555","deliveredUids":["u2"],"seen":0}
		],
		"seens": [
			{"msgId":"401","idTo":"555","seenUids":["u2"],"isGroup":1}
		]
	}`))

	_ = c.Handle.Dispatch(t.Context(), event.Connected{})
	select {
	case <-doneCh:
	case <-time.After(2 * time.Second):
		t.Fatal("dispatcher barrier timeout")
	}

	var dels []event.Delivered
	for len(delCh) > 0 {
		dels = append(dels, <-delCh)
	}
	var seens []event.Seen
	for len(seenCh) > 0 {
		seens = append(seens, <-seenCh)
	}

	// Expected Delivered: 100 (peer1), 103 (peer3), 104 (peer4), 300 (peer5), 400 (group 555). (101 self-echo dropped!)
	if len(dels) != 5 {
		t.Fatalf("got %d Delivered events (%+v), want 5", len(dels), dels)
	}
	if dels[0].ConvID != "peer1" || dels[0].MsgID != "100" || dels[0].CliMsgID != "999001" || dels[0].IsGroup || dels[0].Timestamp != 1734567890123 {
		t.Errorf("dels[0] mismatch: %+v", dels[0])
	}
	if dels[1].ConvID != "peer3" || dels[1].MsgID != "103" {
		t.Errorf("dels[1] threadId fallback mismatch: %+v", dels[1])
	}
	if dels[2].ConvID != "peer4" || dels[2].MsgID != "104" {
		t.Errorf("dels[2] uidFrom fallback mismatch: %+v", dels[2])
	}
	if dels[3].ConvID != "peer5" || dels[3].MsgID != "300" || dels[3].CliMsgID != "3001" || dels[3].IsGroup {
		t.Errorf("dels[3] offline 518 mismatch: %+v", dels[3])
	}
	if dels[4].ConvID != "555" || dels[4].MsgID != "400" || !dels[4].IsGroup {
		t.Errorf("dels[4] offline 519 mismatch: %+v", dels[4])
	}

	// Expected Seen (handleStatusFrame processes seens[] before delivereds[]):
	// 200 (idTo peer2), 201 (group g777), 102 (promoted seen=1), 301 (518 seen=1), 401 (519 seen).
	if len(seens) != 5 {
		t.Fatalf("got %d Seen events (%+v), want 5", len(seens), seens)
	}
	if seens[0].ConvID != "peer2" || seens[0].MsgID != "200" || seens[0].CliMsgID != "888001" || seens[0].IsGroup || seens[0].Timestamp != 1734567900000 {
		t.Errorf("seens[0] idTo seen mismatch: %+v", seens[0])
	}
	if seens[1].ConvID != "g777" || seens[1].MsgID != "201" || !seens[1].IsGroup || seens[1].Timestamp != 1734567901000 {
		t.Errorf("seens[1] group seen mismatch: %+v", seens[1])
	}
	if seens[2].ConvID != "peer1" || seens[2].MsgID != "102" || seens[2].CliMsgID != "c102" || seens[2].IsGroup || seens[2].Timestamp != 1734567899000 {
		t.Errorf("seens[2] seen=1 promotion mismatch: %+v", seens[2])
	}
	if seens[3].ConvID != "peer5" || seens[3].MsgID != "301" || seens[3].IsGroup {
		t.Errorf("seens[3] offline 518 seen=1 mismatch: %+v", seens[3])
	}
	if seens[4].ConvID != "555" || seens[4].MsgID != "401" || !seens[4].IsGroup {
		t.Errorf("seens[4] offline 519 seen mismatch: %+v", seens[4])
	}

	// Verify 557 and 558 ACKs were still sent for 518 and 519.
	if len(sent) != 2 || sent[0].cmd != ws.CmdAckOneOne || sent[1].cmd != ws.CmdAckGroup {
		t.Fatalf("expected 557 + 558 ACKs, got %+v", sent)
	}
}

func TestR2MarkDeliveredV2NormalizesMsgInfos(t *testing.T) {
	var paths []string
	var payloads []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		p, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decrypt %s: %v", r.URL.Path, err)
			return
		}
		payloads = append(payloads, p)
		fmt.Fprint(w, `{"error_code":0,"data":{"ok":true}}`)
	}))
	defer server.Close()

	c := newServiceTestClient(t, server.URL)
	defer c.Close()

	structured := map[string]any{
		"data": []map[string]any{{"cMsgId": "10", "gMsgId": "20", "idTo": "peer1"}},
		"seen": 0,
	}
	if _, err := c.Message.MarkDeliveredV2(t.Context(), ReceiptReq{MsgInfos: structured}); err != nil {
		t.Fatalf("Message.MarkDeliveredV2: %v", err)
	}
	if _, err := c.Group.MarkDeliveredV2(t.Context(), ReceiptReq{MsgInfos: structured}); err != nil {
		t.Fatalf("Group.MarkDeliveredV2: %v", err)
	}
	if len(payloads) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(payloads))
	}
	for i, wantPath := range []string{"/api/message/deliveredv2", "/api/group/deliveredv2"} {
		if paths[i] != wantPath {
			t.Errorf("req[%d] path = %q, want %q", i, paths[i], wantPath)
		}
		strVal, ok := payloads[i]["msgInfos"].(string)
		if !ok || !strings.Contains(strVal, `"gMsgId":"20"`) {
			t.Errorf("req[%d] msgInfos should be JSON string, got %T (%#v)", i, payloads[i]["msgInfos"], payloads[i]["msgInfos"])
		}
	}
}

func TestR2OnlinePresencePingActiveWSAndHTTPFallbackAndDeactiveV2(t *testing.T) {
	// 1. HTTP test server capturing /api/social/profile/ping & /api/social/profile/deactive.
	var httpMu sync.Mutex
	type httpCall struct {
		path    string
		payload map[string]any
	}
	var httpCalls []httpCall
	httpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decrypt %s: %v", r.URL.Path, err)
			return
		}
		httpMu.Lock()
		httpCalls = append(httpCalls, httpCall{path: r.URL.Path, payload: p})
		httpMu.Unlock()
		fmt.Fprint(w, `{"error_code":0,"data":{}}`)
	}))
	defer httpSrv.Close()

	// 2. Live TLS WebSocket server verifying cmd=4 subCmd=1 + reply WITHOUT reqId,
	// and WS error reply triggering HTTP fallback.
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var wsPingActiveCalls atomic.Int32
	var wsGotAt []int
	var wsMu sync.Mutex
	wsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{"chat.zalo.me"}})
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.CloseNow()
		send := func(cmd uint16, subCmd uint8, body string) error {
			return conn.Write(ctx, websocket.MessageBinary, ws.EncodeFrame(ws.Frame{Version: 1, Cmd: cmd, SubCmd: subCmd, Body: []byte(body)}))
		}
		if err := send(ws.CmdAuthen, 1, `{"key":"MDEyMzQ1Njc4OWFiY2RlZg==","data":{"error_code":0,"data":{}}}`); err != nil {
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
			if f.Cmd == ws.CmdPingActive {
				if f.SubCmd != ws.SubKeepAlive {
					t.Errorf("cmd=4 subCmd = %d, want 1", f.SubCmd)
				}
				var body struct {
					At    int    `json:"at"`
					ReqID string `json:"reqId"`
				}
				if err := json.Unmarshal(f.Body, &body); err != nil {
					t.Errorf("unmarshal cmd=4 body: %v", err)
				}
				if body.ReqID != "cmd_4" {
					t.Errorf("cmd=4 reqId = %q, want cmd_4", body.ReqID)
				}
				n := wsPingActiveCalls.Add(1)
				wsMu.Lock()
				wsGotAt = append(wsGotAt, body.At)
				wsMu.Unlock()
				if n == 1 {
					// Real Zalo PC reply on cmd=4 OMITS reqId!
					_ = send(ws.CmdPingActive, 1, `{"error_code":0,"data":""}`)
				} else {
					// Simulate WS cmd=4 error -> PingActive must automatically fall back to HTTP!
					_ = send(ws.CmdPingActive, 1, `{"error_code":-12,"error_message":"ws busy"}`)
				}
			}
		}
	}))
	defer wsSrv.Close()

	c := newServiceTestClient(t, httpSrv.URL)
	defer c.Close()
	c.http.HTTPClient().Transport = wsSrv.Client().Transport
	// Allow both httpSrv (plaintext) and wsSrv (self-signed TLS) through the same client:
	c.registry.RestoreServiceMap([]string{"wss" + strings.TrimPrefix(wsSrv.URL, "https")}, map[string]string{
		endpoints.DomainProfile: httpSrv.URL,
	})

	// A. When WS is NOT connected, PingActive falls back directly to HTTP /api/social/profile/ping.
	if err := c.Profile.PingActive(ctx, ActiveStatusBackground); err != nil {
		t.Fatalf("PingActive offline fallback: %v", err)
	}
	httpMu.Lock()
	if len(httpCalls) != 1 || httpCalls[0].path != "/api/social/profile/ping" || httpCalls[0].payload["status"] != float64(0) {
		t.Fatalf("expected HTTP ping status=0 fallback, got %+v", httpCalls)
	}
	httpCalls = nil
	httpMu.Unlock()

	// B. Connect WS and call PingActive(2): must succeed via WS cmd=4 subCmd=1 with ZERO HTTP calls.
	connected := make(chan struct{}, 1)
	c.Handle.OnConnected(func(context.Context, event.Connected) { connected <- struct{}{} })
	listenDone := make(chan error, 1)
	go func() { listenDone <- c.Listen(ctx) }()
	select {
	case <-connected:
	case err := <-listenDone:
		t.Fatalf("Listen failed early: %v", err)
	case <-ctx.Done():
		t.Fatal("timed out waiting for WS connect")
	}

	if err := c.Profile.PingActive(ctx, ActiveStatusFirstForeground); err != nil {
		t.Fatalf("PingActive over WS cmd=4: %v", err)
	}
	httpMu.Lock()
	if len(httpCalls) != 0 {
		t.Fatalf("WS PingActive unexpectedly hit HTTP: %+v", httpCalls)
	}
	httpMu.Unlock()

	// C. Second WS PingActive returns WS error -> must automatically fall back to HTTP with status=4!
	if err := c.Profile.PingActive(ctx, ActiveStatusKeepBackground); err != nil {
		t.Fatalf("PingActive WS-error fallback: %v", err)
	}
	httpMu.Lock()
	if len(httpCalls) != 1 || httpCalls[0].path != "/api/social/profile/ping" || httpCalls[0].payload["status"] != float64(4) {
		t.Fatalf("expected HTTP fallback status=4 after WS error, got %+v", httpCalls)
	}
	httpCalls = nil
	httpMu.Unlock()

	// D. PingWithStatus and DeactiveV2 HTTP contracts.
	if err := c.Profile.PingWithStatus(ctx, ActiveStatusKeepForeground); err != nil {
		t.Fatalf("PingWithStatus: %v", err)
	}
	if err := c.Profile.DeactiveV2(ctx); err != nil {
		t.Fatalf("DeactiveV2: %v", err)
	}
	httpMu.Lock()
	if len(httpCalls) != 2 {
		t.Fatalf("expected 2 direct HTTP calls, got %+v", httpCalls)
	}
	if httpCalls[0].path != "/api/social/profile/ping" || httpCalls[0].payload["status"] != float64(1) || httpCalls[0].payload["imei"] == "" {
		t.Errorf("PingWithStatus mismatch: %+v", httpCalls[0])
	}
	if httpCalls[1].path != "/api/social/profile/deactive" || httpCalls[1].payload["status"] != float64(0) || httpCalls[1].payload["imei"] == "" {
		t.Errorf("DeactiveV2 mismatch: %+v", httpCalls[1])
	}
	httpMu.Unlock()

	wsMu.Lock()
	if len(wsGotAt) != 2 || wsGotAt[0] != 2 || wsGotAt[1] != 4 {
		t.Errorf("WS cmd=4 at values = %v, want [2 4]", wsGotAt)
	}
	wsMu.Unlock()

	cancel()
	if err := <-listenDone; err != nil && !errors.Is(err, context.Canceled) {
		t.Fatalf("Listen error: %v", err)
	}
}

func TestR2ReactionsReactClientIDMultiRMsgTimestampAndClear(t *testing.T) {
	c, err := NewClient(Config{HandlerWorkers: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.session.SelfID = "777"

	reactCh := make(chan event.Reaction, 16)
	doneCh := make(chan struct{}, 1)
	c.Handle.OnReaction(func(_ context.Context, ev event.Reaction) { reactCh <- ev })
	c.Handle.OnConnected(func(context.Context, event.Connected) { doneCh <- struct{}{} })

	// 1. Multi-target rMsg[] reaction preserving outer cliMsgId (ReactClientID), msgId (ReactMsgID), ts.
	c.handleSocketFrame(ws.Frame{Cmd: 612}, []byte(`{
		"reacts": [
			{
				"actionId": "act1",
				"msgId": "90001",
				"cliMsgId": 1734567890999,
				"uidFrom": "0",
				"idTo": "peer1",
				"ts": "1734567891000",
				"content": "{\"rMsg\":[{\"gMsgID\":\"501\",\"cMsgID\":101},{\"gMsgID\":\"502\",\"cMsgID\":102}],\"rIcon\":\"/-heart\",\"rType\":5}"
			},
			{
				"msgId": "90002",
				"cliMsgId": "1734567892000",
				"uidFrom": "peer1",
				"idTo": "0",
				"ts": 1734567892500,
				"content": "{\"rMsg\":[{\"gMsgID\":\"503\",\"cMsgID\":103}],\"rIcon\":\"\",\"rType\":-1}"
			},
			{
				"msgId": "90003",
				"cliMsgId": "1734567893000",
				"uidFrom": "peer1",
				"idTo": "0",
				"content": "{\"rMsg\":[{\"gMsgID\":\"504\",\"cMsgID\":104}],\"rIcon\":\"\",\"rType\":5}"
			},
			{
				"msgId": "90004",
				"cliMsgId": "1734567894000",
				"uidFrom": "peer1",
				"idTo": "0",
				"content": "{\"rMsg\":[{\"gMsgID\":\"505\",\"cMsgID\":105}],\"rIcon\":\"\",\"rType\":0}"
			}
		]
	}`))

	_ = c.Handle.Dispatch(t.Context(), event.Connected{})
	select {
	case <-doneCh:
	case <-time.After(2 * time.Second):
		t.Fatal("dispatcher barrier timeout")
	}

	var got []event.Reaction
	for len(reactCh) > 0 {
		got = append(got, <-reactCh)
	}
	if len(got) != 5 {
		t.Fatalf("got %d reactions (%+v), want 5", len(got), got)
	}
	// Item 0 & 1: both rMsg[] targets preserve outer ReactClientID, ReactMsgID, Timestamp.
	if got[0].MsgID != "501" || got[0].CliMsgID != "101" || got[0].ReactClientID != "1734567890999" || got[0].ReactMsgID != "90001" ||
		!got[0].IsSelf || got[0].Icon != model.ReactHeart || got[0].RType != 5 || got[0].Timestamp.UnixMilli() != 1734567891000 {
		t.Errorf("got[0] mismatch: %+v", got[0])
	}
	if got[1].MsgID != "502" || got[1].CliMsgID != "102" || got[1].ReactClientID != "1734567890999" || got[1].ReactMsgID != "90001" ||
		got[1].Icon != model.ReactHeart || got[1].RType != 5 {
		t.Errorf("got[1] second rMsg mismatch: %+v", got[1])
	}
	// Item 2: rType == -1 is Clear.
	if got[2].MsgID != "503" || got[2].CliMsgID != "103" || got[2].ReactClientID != "1734567892000" || got[2].Icon != model.ReactClear || got[2].RType != -1 || got[2].Timestamp.UnixMilli() != 1734567892500 {
		t.Errorf("got[2] clear mismatch: %+v", got[2])
	}
	// Item 3: empty rIcon with rType=5 resolves to Heart (NOT Clear!).
	if got[3].MsgID != "504" || got[3].Icon != model.ReactHeart || got[3].RType != 5 {
		t.Errorf("got[3] empty rIcon rType=5 mismatch: %+v", got[3])
	}
	// Item 4: empty rIcon with rType=0 resolves to Haha (NOT Clear!).
	if got[4].MsgID != "505" || got[4].Icon != model.ReactHaha || got[4].RType != 0 {
		t.Errorf("got[4] empty rIcon rType=0 mismatch: %+v", got[4])
	}

	// Verify reaction domain normalization alias in endpoints.Registry.
	reg := endpoints.NewRegistry()
	reg.IngestServerConfig(map[string]any{
		"zpw_service_map_new": map[string]any{"apiReactionDomain": "https://react-custom.example/"},
	})
	if resolved := reg.Resolve(endpoints.DomainReaction); resolved != "https://react-custom.example" {
		t.Fatalf("DomainReaction resolved to %q, want https://react-custom.example", resolved)
	}
}

func TestR2SyncV2WS592And590AndControlDispatch(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	type wsReq struct {
		cmd    uint16
		subCmd uint8
		body   map[string]any
	}
	var reqMu sync.Mutex
	var reqs []wsReq
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
			reqMu.Lock()
			reqs = append(reqs, wsReq{cmd: f.Cmd, subCmd: f.SubCmd, body: body})
			reqMu.Unlock()
			id := fieldString(f.Body, "reqId")
			switch f.Cmd {
			case ws.CmdSyncMessageMobileWakeUp:
				_ = send(f.Cmd, fmt.Sprintf(`{"error_code":0,"data":{"reqId":%q,"data":{"awake":true}}}`, id))
			case ws.CmdSyncMessageRequest:
				_ = send(f.Cmd, fmt.Sprintf(`{"error_code":0,"data":{"reqId":%q,"data":{"syncId":"sync-1","chunks":[{"id":1}]}}}`, id))
			case ws.CmdSyncMessageAckDelete:
				_ = send(f.Cmd, fmt.Sprintf(`{"error_code":0,"data":{"reqId":%q,"data":{"deleted":true}}}`, id))
			}
		}
	}))
	defer server.Close()

	c, err := NewClient(Config{HTTPClient: server.Client(), HandlerWorkers: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.registry.RestoreServiceMap([]string{"wss" + strings.TrimPrefix(server.URL, "https")}, nil)
	c.authenticated = true

	connected := make(chan struct{}, 1)
	syncCh := make(chan event.SyncState, 8)
	ctrlCh := make(chan event.ControlEvent, 8)
	c.Handle.OnConnected(func(context.Context, event.Connected) { connected <- struct{}{} })
	c.Handle.OnSyncState(func(_ context.Context, ev event.SyncState) { syncCh <- ev })
	c.Handle.OnControlEvent(func(_ context.Context, ev event.ControlEvent) { ctrlCh <- ev })

	done := make(chan error, 1)
	go func() { done <- c.Listen(ctx) }()
	select {
	case <-connected:
	case err := <-done:
		t.Fatalf("Listen error: %v", err)
	case <-ctx.Done():
		t.Fatal("connect timeout")
	}

	raw, err := c.Cloud.RequestSyncV2(ctx,
		map[string]any{"syncId": "sync-1"},
		map[string]any{"syncId": "sync-1", "req": map[string]any{"batchSize": 50}},
	)
	if err != nil {
		t.Fatalf("RequestSyncV2: %v", err)
	}
	if !strings.Contains(string(raw), `"syncId":"sync-1"`) {
		t.Fatalf("RequestSyncV2 reply = %s", raw)
	}
	wakeRaw, err := c.Cloud.RequestMobileWakeUp(ctx, map[string]any{"syncId": "sync-1"})
	if err != nil || !strings.Contains(string(wakeRaw), `"awake":true`) {
		t.Fatalf("RequestMobileWakeUp = %s err=%v", wakeRaw, err)
	}
	ackRaw, err := c.Cloud.AckDeleteSyncSession(ctx, map[string]any{"syncId": "sync-1"})
	if err != nil || !strings.Contains(string(ackRaw), `"deleted":true`) {
		t.Fatalf("AckDeleteSyncSession = %s err=%v", ackRaw, err)
	}

	reqMu.Lock()
	if len(reqs) != 3 {
		t.Fatalf("expected 3 WS sync frames (590, 592, 591), got %d: %+v", len(reqs), reqs)
	}
	if reqs[0].cmd != 590 {
		t.Errorf("req[0] expected 590 first (never 592 before 590), got %d", reqs[0].cmd)
	} else if inner, ok := reqs[0].body["data"].(map[string]any); !ok || inner["syncId"] != "sync-1" || inner["toDevice"] != float64(SyncV2DeviceMobile) || inner["syncType"] != float64(SyncV2TypeFull) || inner["ver"] != float64(1) {
		t.Errorf("req[0] 590 expected wrapped Sync V2 data envelope, got %#v", reqs[0].body)
	}
	if reqs[1].cmd != 592 || reqs[1].body["syncId"] != "sync-1" || reqs[1].body["toDevice"] != float64(SyncV2DeviceMobile) {
		t.Errorf("req[1] 592 idle wakeup mismatch: %+v", reqs[1])
	}
	if reqs[2].cmd != 591 {
		t.Errorf("req[2] expected 591, got %d", reqs[2].cmd)
	} else if inner, ok := reqs[2].body["data"].(map[string]any); !ok || inner["syncId"] != "sync-1" || inner["toDevice"] != float64(SyncV2DeviceMobile) {
		t.Errorf("req[2] 591 expected wrapped data envelope with toDevice=%d, got %#v", SyncV2DeviceMobile, reqs[2].body)
	}
	reqMu.Unlock()

	// Drain any SyncState events emitted by 592/590/591 replies.
	cancel()
	if err := <-done; err != nil && !errors.Is(err, context.Canceled) {
		t.Fatalf("Listen exit error: %v", err)
	}
	for len(syncCh) > 0 {
		<-syncCh
	}
	for len(ctrlCh) > 0 {
		<-ctrlCh
	}

	// Verify syncmsgmb / transfer_error control dispatch (object AND stringified content, plus empty act_type).
	c.handleSocketFrame(ws.Frame{Cmd: 601}, []byte(`{
		"controls": [
			{"content": {"act": "transfer_error", "act_type": "syncmsgmb", "data": "{\"errCode\":500}"}},
			{"content": "{\"act\":\"transfer_error\",\"act_type\":\"\",\"data\":{\"reason\":\"timeout\"}}"}
		]
	}`))
	for i, wantActType := range []string{"syncmsgmb", ""} {
		select {
		case ss := <-syncCh:
			if ss.Action != "transfer_error" || ss.ActType != wantActType || len(ss.Data) == 0 {
				t.Errorf("SyncState[%d] = %+v, want act=transfer_error actType=%q", i, ss, wantActType)
			}
		case <-time.After(time.Second):
			t.Fatalf("missing SyncState[%d]", i)
		}
		select {
		case ce := <-ctrlCh:
			if ce.Action != "transfer_error" || ce.ActType != wantActType {
				t.Errorf("ControlEvent[%d] = %+v, want act=transfer_error actType=%q", i, ce, wantActType)
			}
		case <-time.After(time.Second):
			t.Fatalf("missing ControlEvent[%d]", i)
		}
	}
}
