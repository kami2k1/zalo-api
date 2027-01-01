package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/internal/crypto"
	"github.com/kami2k1/zalo-api/internal/ws"
	"github.com/kami2k1/zalo-api/model"
)

func TestDecodeMessageReceiptPreloadAndLive(t *testing.T) {
	const id = "9007199254740993123"
	group, ok := DecodeMessageReceipt(json.RawMessage(`{"msgId":"0","globalMsgId":9007199254740993123,"cliMsgId":87,"groupId":51,"seenUids":[42,"43"],"receiveAt":"18000","ts":17000}`), "11", false, false)
	if !ok || !group.IsGroup || !group.Seen || !group.GlobalOnly || group.ConvID != "51" || group.MsgID != id || group.CliMsgID != "87" ||
		group.Timestamp != 18000 || len(group.UIDs) != 2 || group.UIDs[0] != "42" || group.UIDs[1] != "43" {
		t.Fatalf("bad group receipt: %+v", group)
	}
	direct, ok := DecodeMessageReceipt(json.RawMessage(`{"realMsgId":"85","deliveredUids":["11","32"],"ts":284}`), "11", false, false)
	if !ok || direct.IsGroup || direct.Seen || direct.ConvID != "32" || direct.MsgID != "85" || direct.Timestamp != 284 {
		t.Fatalf("bad direct receipt: %+v", direct)
	}
	for _, bad := range []string{
		`{"msgId":"87","idTo":"51","isGroup":1,"seenUids":["11"]}`,
		`{"msgId":"87","idTo":"51","seenUids":["u11","0"]}`,
		`{"msgId":"87","idTo":"51","seenUids":["11"],"deliveredUids":["32"]}`,
		`{"msgId":"87","deliveredUids":["11"]}`,
		`{"msgId":"87","isGroup":1,"seenUids":["99"]}`,
		`{"convId":"g22","seen":1}`,
		`{invalid`,
	} {
		if r, ok := DecodeMessageReceipt(json.RawMessage(bad), "11", false, false); ok {
			t.Fatalf("misattributed receipt: %+v", r)
		}
	}
	mixed, ok := DecodeMessageReceipt(json.RawMessage(`{"msgId":"88","groupId":"51","seenUids":["11","32","33"]}`), "11", true, true)
	if !ok || mixed.GlobalOnly || len(mixed.UIDs) != 2 || mixed.UIDs[0] != "32" || mixed.UIDs[1] != "33" {
		t.Fatalf("mixed receipt: %+v", mixed)
	}
}

func TestReceiptConfigDefaultsAndServerOverride(t *testing.T) {
	c := &Client{}
	if p := c.ReceiptConfig(); p.UseV1 || p.RetryV1 {
		t.Fatalf("wrong old-session defaults: %+v", p)
	}
	c.ingestServerInfoConfig(map[string]any{
		"setttings": map[string]any{"features": map[string]any{"ack_seen": map[string]any{"v2_enable": "0", "v1_retry": true}}},
		"settings":  map[string]any{"features": map[string]any{"ack_seen": map[string]any{"v2_enable": true}}},
	})
	c.ingestServerInfoConfig(map[string]any{"settings": map[string]any{"features": map[string]any{}}})
	if p := c.ReceiptConfig(); !p.UseV1 || !p.RetryV1 {
		t.Fatalf("lost server override: %+v", p)
	}
	c.ingestServerInfoConfig(map[string]any{"settings": map[string]any{"features": map[string]any{
		"ack_seen": map[string]any{"v2_enable": true},
	}}})
	saved, err := json.Marshal(c.session)
	if err != nil {
		t.Fatal(err)
	}
	var restored Client
	if err := json.Unmarshal(saved, &restored.session); err != nil {
		t.Fatal(err)
	}
	if p := restored.ReceiptConfig(); p.UseV1 || !p.RetryV1 {
		t.Fatalf("partial config was not preserved: %+v", p)
	}
}

func TestLegacyReceiptRequestsPreserveDecimalIDs(t *testing.T) {
	bodies := make(chan string, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
			return
		}
		plain, err := crypto.DecryptSessionString(r.Form.Get("params"), serviceTestSessionKey)
		if err != nil {
			t.Error(err)
			return
		}
		bodies <- r.URL.Path + " " + string(plain)
		fmt.Fprint(w, `{"error_code":0,"data":{}}`)
	}))
	defer server.Close()
	c := newServiceTestClient(t, server.URL)
	defer c.Close()
	req := ReceiptReq{MsgInfos: `{"data":[{"gmi":"9007199254740993"},{"gmi":9007199254740995}],"grid":"51","senderId":"23","seen":0}`}
	for _, item := range []struct {
		fn   func(context.Context, ReceiptReq) (json.RawMessage, error)
		want string
	}{
		{c.Message.MarkSeen, `/api/message/seen {"msg_ids":[9007199254740993,9007199254740995],"senderId":23}`},
		{c.Group.MarkSeen, `/api/group/seen {"grid":51,"msg_ids":[9007199254740993,9007199254740995]}`},
		{c.Message.MarkDelivered, `/api/message/delivered {"msg_ids":[9007199254740993,9007199254740995],"seen":0}`},
		{c.Group.MarkDelivered, `/api/group/delivered {"grid":51,"msg_ids":[9007199254740993,9007199254740995],"seen":0}`},
	} {
		if _, err := item.fn(t.Context(), req); err != nil {
			t.Fatal(err)
		}
		if got := <-bodies; got != item.want {
			t.Errorf("got %s, want %s", got, item.want)
		}
	}
	for _, malformed := range []string{`{}`, `{"msg_ids":[0],"grid":"51"}`, `{"data":[{"gmi":"-1"}],"grid":51}`, `{"msg_ids":[5],"grid":"not-a-number"}`} {
		if _, err := c.Group.MarkSeen(t.Context(), ReceiptReq{MsgInfos: malformed}); err == nil {
			t.Errorf("invalid payload accepted: %s", malformed)
		}
	}
	if len(bodies) != 0 {
		t.Fatal("malformed payload reached transport")
	}
}

func TestLastSeenSocket577AndNestedHTTP(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)
	defer cancel()
	const data = `{"clearUnreadInfo":[{"idTo":"51","isGroup":1,"lastMsgId":"9007199254740993"}]}`
	ids := map[string]any{"group": []string{"51"}, "oneone": []string{"23"}}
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
			t.Error(err)
			return
		}
		for n := 0; ; {
			_, raw, err := conn.Read(ctx)
			if err != nil {
				return
			}
			f, err := ws.DecodeFrame(raw)
			if err != nil {
				t.Error(err)
				return
			}
			if f.Cmd == ws.CmdPing {
				continue
			}
			id := fieldString(f.Body, "reqId")
			wantCmd := uint16(577)
			if n == 2 {
				wantCmd = 614
			}
			if n == 3 {
				wantCmd = 578
			}
			if f.Cmd != wantCmd || f.SubCmd != 0 || id == "" {
				t.Errorf("unexpected last seen frame %d/%d", f.Cmd, f.SubCmd)
			}
			reply := data
			if n == 3 {
				checkWireJSON(t, f.Body, fmt.Sprintf(`{"subtabs":[{"sct":1,"id":0},{"sct":3,"id":0}],"reqId":%q}`, id))
				reply = `{"clearUnreadInfo":[{"idTo":"0","sct":1,"lastMsgId":"9007199254740993"},{"idTo":0,"sct":"3","ts":1777123456789},{"idTo":-1,"sct":1,"lastMsgId":"40"},{"idTo":0,"sct":2,"ts":"1234"}]}`
			} else {
				checkWireJSON(t, f.Body, fmt.Sprintf(`{"group":["51"],"oneone":["23"],"reqId":%q}`, id))
			}
			code := 0
			if n == 1 {
				code = -69
			}
			if err := send(f.Cmd, fmt.Sprintf(`{"data":{"reqId":%q,"data":{"error_code":%d,"data":%s}}}`, id, code, reply)); err != nil {
				return
			}
			n++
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
	c.Handle.OnConnected(func(context.Context, event.Connected) { connected <- struct{}{} })
	done := make(chan error, 1)
	go func() { done <- c.Listen(ctx) }()
	select {
	case <-connected:
	case err := <-done:
		t.Fatalf("Listen: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if raw, err := c.Conv.GetLastSeen(ctx, ids); err != nil || string(raw) != data {
		t.Fatalf("socket returned %s, %v", raw, err)
	}
	var api *APIError
	if _, err := c.Conv.GetLastSeen(ctx, ids); !errors.As(err, &api) || api.ErrorCode != -69 || api.ServiceCode != 577 {
		t.Fatalf("nested server error was lost: %v", err)
	}
	if raw, err := c.Message.GetLastSeenReact(ctx, LastSeenReactReq{GroupIDs: []model.ID{"g51"}, UserIDs: []model.ID{"23"}}); err != nil || string(raw) != data {
		t.Fatalf("reaction status on socket 614: %s %v", raw, err)
	}
	c.ingestReceiptConfig(map[string]any{"settings": map[string]any{"features": map[string]any{"unread_sub_chat_tab": map[string]any{"enable_seen_by_ts": 3}}}})
	tabs, err := c.Conv.GetLastSeenTabs(ctx, []ChatTab{ChatTabOther})
	if err != nil || len(tabs) != 2 || tabs[0].Tab != ChatTabOther || tabs[0].MessageID != "9007199254740993" || tabs[1].TimestampMS != 1777123456789 {
		t.Fatalf("bad 578 reply %+v %v", tabs, err)
	}
	cancel()
	if err := <-done; err != nil && !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := encryptedPayloadFromRequest(r)
		if err != nil || p["param"] != `{"group":["51"],"oneone":["23"]}` || r.URL.Path != "/api/preloadconvers/get-last-seen" {
			t.Errorf("HTTP last seen request: %v, %v", p, err)
		}
		fmt.Fprintf(w, `{"error_code":0,"data":{"data":%q}}`, `{"error_code":0,"data":`+data+`}`)
	}))
	defer httpServer.Close()
	httpClient := newServiceTestClient(t, httpServer.URL)
	defer httpClient.Close()
	if raw, err := httpClient.Conv.GetLastSeen(t.Context(), ids); err != nil || string(raw) != data {
		t.Fatalf("HTTP returned %s, %v", raw, err)
	}
}

func TestReactionControlDoesNotClearMessageUnread(t *testing.T) {
	c, err := NewClient(Config{HandlerWorkers: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	seen, reads, reacts := make(chan event.ClearUnread, 4), make(chan event.ReactionRead, 4), make(chan event.Reaction, 4)
	c.Handle.OnClearUnread(func(_ context.Context, v event.ClearUnread) { seen <- v })
	c.Handle.OnReactionRead(func(_ context.Context, v event.ReactionRead) { reads <- v })
	c.Handle.OnReaction(func(_ context.Context, v event.Reaction) { reacts <- v })
	c.handleControlFrame(ws.Frame{Cmd: 613}, []byte(`{"clearUnreads":[{"type":1,"idTo":"52","isGroup":1,"lastMsgId":"9999999999999999991"},{"type":2,"idTo":"52","isGroup":1,"lastMsgId":"200"}]}`))
	c.handleControlFrame(ws.Frame{Cmd: 612}, []byte(`{"reactions":[{"idTo":"g52","uidFrom":"72","msgId":"9007199254740999","content":{"rIcon":"/-strong","rType":3,"rMsg":[{"gMsgID":"700"},{"gMsgID":"701"}]}}]}`))
	select {
	case r := <-reads:
		if !r.IsGroup || r.ConvID != "52" || r.LastReactionID != "9999999999999999991" {
			t.Fatal(r)
		}
	case <-time.After(time.Second):
		t.Fatal("missing reaction cursor")
	}
	for _, mid := range []model.ID{"700", "701"} {
		select {
		case r := <-reacts:
			if !r.IsGroup || r.GroupID != "g52" || r.MsgID != mid || r.ReactMsgID != "9007199254740999" {
				t.Fatalf("wrong target %+v", r)
			}
		case <-time.After(time.Second):
			t.Fatal("missing reaction")
		}
	}
	if len(seen) != 0 || len(reads) != 0 {
		t.Fatal("reaction crossed into conversation read state")
	}
	for _, mid := range []model.ID{"", "0", "000", "-1", "null", "4.5", "1e5"} {
		if (event.ClearUnread{LastMsgID: mid}).HasMessageCursor() {
			t.Fatalf("accepted %s", mid)
		}
	}
	if !(event.ClearUnread{LastMsgID: "9999999999999999991"}).HasMessageCursor() {
		t.Fatal("lost large message cursor")
	}
}
