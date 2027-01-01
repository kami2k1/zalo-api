package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/internal/ws"
)

func TestSocketRequestMatching(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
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
		if err := send(1, `{"key":"MDEyMzQ1Njc4OWFiY2RlZg==","data":{"error_code":0,"data":{}}}`); err != nil {
			t.Error(err)
			return
		}
		var frames []ws.Frame
		for len(frames) < 4 {
			_, raw, err := conn.Read(ctx)
			if err != nil {
				t.Error(err)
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
			prefix := "signal_req_"
			if f.Cmd == 800 {
				prefix = "req_"
			}
			if !strings.HasPrefix(id, prefix) || f.SubCmd != 0 || f.Version != 1 {
				t.Errorf("bad frame %d/%d/%d or request ID %q", f.Version, f.Cmd, f.SubCmd, id)
			}
			switch f.Cmd {
			case 541:
				checkWireJSON(t, f.Body, fmt.Sprintf(`{"reqId":%q,"data":{"uids":[{"uid":"42","deviceId":2}],"isReInit":0,"msgInfoNoti":0,"isAutoUpgrade":0}}`, id))
			case 564:
				checkWireJSON(t, f.Body, fmt.Sprintf(`{"reqId":%q,"data":{"platformType":2}}`, id))
			case 800:
				name := uploadRequestFileID(f.Body)
				if name != "audio" && name != "video" {
					t.Errorf("unexpected file: %s", name)
				}
				checkWireJSON(t, f.Body, fmt.Sprintf(`{"reqId":%q,"clientType":30,"clientVersion":694,"httpVer":1,"destId":"42","destType":3,"payload":[{"cliFileId":%q,"fileName":"test.bin","fileSize":12}]}`, id, name))
			default:
				t.Errorf("wrong command %d", f.Cmd)
			}
			frames = append(frames, f)
		}
		for i := len(frames) - 1; i >= 0; i-- {
			f := frames[i]
			id := fieldString(f.Body, "reqId")
			response := fmt.Sprintf(`{"error_code":0,"data":{"reqId":%q,"urls":[{"cliFileId":%q,"listUrls":[]}]}}`, id, uploadRequestFileID(f.Body))
			if f.Cmd == 541 {
				response = fmt.Sprintf(`{"data":{"reqId":%q,"data":{"keys":[]}}}`, id)
			}
			if f.Cmd == 564 {
				response = fmt.Sprintf(`{"data":{"reqId":%q,"data":{"err":-1}}}`, id)
			}
			if err := send(999, fmt.Sprintf(`{"reqId":%q,"data":{"kind":"wrong"}}`, id)); err != nil {
				t.Error(err)
				return
			}
			if err := send(f.Cmd, response); err != nil {
				t.Error(err)
				return
			}
		}
		_, _, _ = conn.Read(ctx)
	}))
	defer server.Close()
	c, err := NewClient(Config{HTTPClient: server.Client()})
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
		t.Fatalf("Listen %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	results := make(chan error, 4)
	for _, kind := range []string{"audio", "video", "bundle", "status"} {
		go func() {
			var data json.RawMessage
			var err error
			payload := map[string]any{"clientType": 30, "clientVersion": 694, "httpVer": 1, "destId": "42", "destType": 3, "payload": []map[string]any{{"cliFileId": kind, "fileName": "test.bin", "fileSize": 12}}}
			var valid bool
			switch kind {
			case "bundle":
				payload = map[string]any{"uid": "42", "deviceId": 2}
				data, err = c.E2EE.GetKey(ctx, payload)
				valid = string(data) == `{"keys":[]}`
			case "status":
				data, err = c.E2EE.GetKeyID(ctx, nil)
				valid = string(data) == `{"keyId":null,"submitTs":null}`
			default:
				data, err = c.File.GetMediaUploadURL(ctx, payload)
				var reply struct {
					URLs []struct {
						CliFileID string
						ListURLs  []string
					}
				}
				valid = json.Unmarshal(data, &reply) == nil && len(reply.URLs) == 1 && reply.URLs[0].CliFileID == kind && reply.URLs[0].ListURLs != nil
			}
			if err == nil && (!valid || payload["reqId"] != nil) {
				err = fmt.Errorf("response mismatch for %s: %s", kind, data)
			}
			results <- err
		}()
	}
	for i := 0; i < 4; i++ {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	cancel()
	if err := <-done; err != nil && !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
	if len(c.requests.pending) != 0 {
		t.Fatal("request leak")
	}
}

func TestSocketFailureAndCancelledWaiters(t *testing.T) {
	var r socketRequests
	k := socketRequest{541, "abc"}
	ch := make(chan socketResult, 1)
	r.pending = map[socketRequest]chan socketResult{k: ch}
	r.resolve(541, []byte(`{"error_code":-42,"data":{"reqId":"abc"}}`))
	select {
	case v := <-ch:
		var api *APIError
		if !errors.As(v.err, &api) || api.ErrorCode != -42 {
			t.Fatalf("error: %v", v.err)
		}
	default:
		t.Fatal("missing error response")
	}
	r.pending[k] = ch
	r.disconnect()
	if v := <-ch; !errors.Is(v.err, ErrSocketClosed) {
		t.Fatal(v.err)
	}
}

func TestSocketReplyShapes(t *testing.T) {
	for _, tc := range []struct {
		name, wire, want string
		code             int
		message          string
	}{
		{"bare", `{"reqId":9007199254740993,"keys":[1]}`, `{"reqId":9007199254740993,"keys":[1]}`, 0, ""},
		{"wrapped", `{"data":{"reqId":"9007199254740993","keys":[1]}}`, `{"reqId":"9007199254740993","keys":[1]}`, 0, ""},
		{"inner data", `{"data":{"reqId":"9007199254740993","data":{"keys":[]}}}`, `{"keys":[]}`, 0, ""},
		{"inner error", `{"error_code":0,"data":{"err":-50,"error_message":"inner","reqId":"9007199254740993","data":{}}}`, `{}`, -50, "inner"},
		{"outer error", `{"error":-40,"error_message":"outer","data":{"reqId":"9007199254740993","error_code":-30,"data":null}}`, `null`, -40, "outer"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ch := make(chan socketResult, 1)
			r := socketRequests{pending: map[socketRequest]chan socketResult{{541, "9007199254740993"}: ch}}
			r.resolve(541, []byte(tc.wire))
			select {
			case result := <-ch:
				if string(result.data) != tc.want {
					t.Errorf("got %s, want %s", result.data, tc.want)
				}
				var api *APIError
				if tc.code == 0 && result.err != nil {
					t.Fatal(result.err)
				}
				if tc.code != 0 && (!errors.As(result.err, &api) || api.ErrorCode != tc.code || api.Message != tc.message || api.ServiceCode != 541) {
					t.Fatalf("wrong API error: %v", result.err)
				}
			default:
				t.Fatal("request was not resolved")
			}
		})
	}
}

func TestAsyncMediaCompletionFields(t *testing.T) {
	c, err := NewClient(Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	for _, tc := range []struct {
		wire, want string
	}{
		{`{"act_type":"photo_success","data":{"fileId":9876543210123456789,"thumb":"preview"}}`, ""},
		{`{"act_type":"photo_success","data":{"fileId":9876543210123456789,"hdUrl":"image"}}`, "image"},
		{`{"act_type":"photo_success","data":"{\"fileId\":9876543210123456789,\"normalUrl\":\"photo\"}"}`, "photo"},
		{`{"act_type":"voice_aac_success","fileId":"9876543210123456789","data":{"2":"voice"}}`, "voice"},
	} {
		c.handleSocketFrame(ws.Frame{Cmd: 601}, []byte(tc.wire))
		raw, err := c.File.finishUpload(context.Background(), UploadChunkReq{}, json.RawMessage(`{"fileId":9876543210123456789}`))
		if tc.want == "" {
			if !errors.Is(err, ErrUploadPending) {
				t.Fatalf("thumbnail alone completed upload: %s, %v", raw, err)
			}
		} else if err != nil || fieldString(raw, "url") != tc.want {
			t.Errorf("got %s, %v for %s", raw, err, tc.wire)
		}
	}
}

func TestMediaNotResentWhenPending(t *testing.T) {
	var n atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		switch r.URL.Path {
		case "/api/message/photo":
			fmt.Fprint(w, `{"error_code":0,"data":{"msgId":"42"}}`)
		case "/api/message/video/thumb/upload":
			fmt.Fprint(w, `{"error_code":0,"data":{"thumbUrl":"preview"}}`)
		default:
			fmt.Fprint(w, `{"error_code":0,"data":{"fileId":9876543210123456789}}`)
		}
	}))
	defer s.Close()
	c := newServiceTestClient(t, s.URL)
	defer c.Close()
	ctx := context.Background()
	req := SendPhotoReq{TargetID: "100", FileName: "photo.jpg", Content: []byte("photo")}
	if _, err := c.File.SendPhoto(ctx, req); !errors.Is(err, ErrUploadPending) || n.Load() != 1 {
		t.Fatalf("photo: %v, requests %d", err, n.Load())
	}
	if _, err := c.File.SendPhotoDirect(ctx, req); err != nil || n.Load() != 2 {
		t.Fatalf("direct photo: %v, requests %d", err, n.Load())
	}
	if _, err := c.File.SendVoice(ctx, SendVoiceReq{TargetID: "100", Content: []byte("audio")}); !errors.Is(err, ErrUploadPending) || n.Load() != 3 {
		t.Fatalf("voice: %v, requests %d", err, n.Load())
	}
	if data, err := c.File.UploadVideoThumb(ctx, "100", false, "", []byte("thumb"), ""); err != nil || fieldString(data, "thumbUrl") != "preview" || n.Load() != 4 {
		t.Fatalf("video thumbnail: %s, %v, requests %d", data, err, n.Load())
	}
	data, err := c.File.UploadAsyncChunk(ctx, UploadChunkReq{TargetID: "100", FileName: "two.bin", Content: make([]byte, 2*1024*1024+1)})
	if !errors.Is(err, ErrUploadPending) || n.Load() != 6 || string(data) != `{"fileId":9876543210123456789}` {
		t.Fatalf("two chunks: %s, %v, requests %d", data, err, n.Load())
	}
}

func TestUploadCompletionAndCancellation(t *testing.T) {
	c, err := NewClient(Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.eventCtx = context.Background()
	req := UploadChunkReq{TotalChunk: 2, ChunkID: 2}
	data := json.RawMessage(`{"fileId":9876543210123456789,"name":"clip"}`)
	complete := func() {
		c.handleSocketFrame(ws.Frame{Cmd: 601}, []byte(`{"controls":[{"content":{"act_type":"video_done","fileId":9876543210123456789,"data":{"fileUrl":"https://example.test/media"}}}]}`))
	}
	complete()
	for i := 0; i < 2; i++ {
		if i == 1 {
			go complete()
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		raw, err := c.File.finishUpload(ctx, req, data)
		cancel()
		if err != nil || fieldString(raw, "url") != "https://example.test/media" || fieldString(raw, "name") != "clip" {
			t.Fatalf("result %s err %v", raw, err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := c.File.finishUpload(ctx, req, data); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	if len(c.uploads.waiting) != 0 || len(c.uploads.ready) != 0 {
		t.Fatal("leaked completion")
	}
	for i := 0; i < maxEarlyUploads+5; i++ {
		c.uploads.complete(fmt.Sprint(i), data)
	}
	if len(c.uploads.ready) > maxEarlyUploads {
		t.Fatal("unbounded completion cache")
	}
}

func uploadRequestFileID(body []byte) string {
	var req struct{ Payload []struct{ CliFileID string } }
	if json.Unmarshal(body, &req) != nil || len(req.Payload) != 1 {
		return ""
	}
	return req.Payload[0].CliFileID
}

func TestPCSocketStatus(t *testing.T) {
	for _, tc := range []struct {
		name string
		cmd  uint16
		wire string
		code int
		want string
	}{
		{"nested error", 541, `{"data":{"reqId":"a","data":{"err":-9,"errData":[{"deviceId":2}]}}}`, -9, `{"err":-9,"errData":[{"deviceId":2}]}`},
		{"stringified error", 541, `{"error_code":-42,"data":"{\"data\":{\"reqId\":\"a\",\"data\":{\"err\":-9}}}"}`, -42, `{"err":-9}`},
		{"unknown registration", 564, `{"data":{"reqId":"a","data":{"err":-1}}}`, 0, `{"keyId":null,"submitTs":null}`},
		{"outer error", 564, `{"error_code":-1,"data":{"reqId":"a","data":{"err":-1}}}`, -1, `{"err":-1}`},
		{"registration failure", 564, `{"reqId":"a","data":{"error_code":-4,"err":-1}}`, -4, `{"error_code":-4,"err":-1}`},
		{"other signal", 541, `{"reqId":"a","data":{"err":-1}}`, -1, `{"err":-1}`},
		{"upload data", 800, `{"reqId":"a","data":{"err":-1}}`, 0, `{"err":-1}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key, result, ok := parseSocketReply(tc.cmd, []byte(tc.wire))
			if !ok || key != (socketRequest{tc.cmd, "a"}) || string(result.data) != tc.want {
				t.Fatalf("incorrect reply: %v %s", key, result.data)
			}
			if tc.code == 0 {
				if result.err != nil {
					t.Fatal(result.err)
				}
				return
			}
			var api *APIError
			if !errors.As(result.err, &api) || api.ErrorCode != tc.code || api.ServiceCode != int(tc.cmd) || !bytes.Equal(api.Data, result.data) {
				t.Fatalf("incorrect API error: %v", result.err)
			}
		})
	}
}

func TestPCBundleRequest(t *testing.T) {
	input := map[string]any{"uid": "42", "isReInit": true, "msgInfoNoti": false, "isAutoUpgrade": true}
	before, _ := json.Marshal(input)
	got, err := bundleRequest(input)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(got)
	checkWireJSON(t, raw, `{"uids":[{"uid":"42","deviceId":-1}],"isReInit":1,"msgInfoNoti":0,"isAutoUpgrade":1}`)
	after, _ := json.Marshal(input)
	if !bytes.Equal(before, after) {
		t.Error("mutated single request")
	}
	entries := []map[string]any{{"uid": uint64(9007199254740993)}, {"uid": "43", "deviceId": 0}}
	got, err = bundleRequest(map[string]any{"uids": entries})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ = json.Marshal(got["uids"])
	if string(raw) != `[{"deviceId":-1,"uid":9007199254740993},{"deviceId":0,"uid":"43"}]` || entries[0]["deviceId"] != nil {
		t.Fatalf("batch request changed IDs or mutated input %s", raw)
	}
	for _, bad := range []map[string]any{nil, {"uids": []any{}}, {"uids": []any{nil}}, {"uid": ""}, {"uids": []any{"bad"}}, {"uid": true}, {"uid": []int{3}}, {"uid": "42", "deviceId": 1.5}} {
		if _, err := bundleRequest(bad); err == nil {
			t.Errorf("accepted %v", bad)
		}
	}
}
