package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/internal/ws"
)

func TestRejectedSessionAndLogout(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /api/login/getLoginInfo":
			fmt.Fprint(w, `{"error_code":-123,"error_message":"session rejected by mock"}`)
		case "GET /api/login/getServerInfo", "GET /api/login/logOut", "POST /api/v2/login/logOut":
			fmt.Fprint(w, `{"error_code":0,"data":{}}`)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer s.Close()
	for _, check := range []struct {
		name string
		run  func(context.Context, *AuthService) error
	}{
		{"RefreshSession", func(ctx context.Context, a *AuthService) error { return a.RefreshSession(ctx) }},
		{"LoginQR", func(ctx context.Context, a *AuthService) error { return a.LoginQR(ctx, LoginQROptions{}) }},
		{"GetLoginInfo", func(ctx context.Context, a *AuthService) error { _, err := a.GetLoginInfo(ctx); return err }},
	} {
		t.Run(check.name, func(t *testing.T) {
			c := newServiceTestClient(t, s.URL)
			defer c.Close()
			listener, stop := context.WithCancel(t.Context())
			defer stop()
			c.socketCancel = stop
			var apiErr *APIError
			if err := check.run(t.Context(), c.Auth); !errors.As(err, &apiErr) || apiErr.ErrorCode != -123 {
				t.Fatalf("expected server rejection, got %v", err)
			}
			if c.isAuthenticated() || listener.Err() == nil {
				t.Fatal("rejected session still active")
			}
		})
	}
	for _, logout := range []struct {
		name string
		run  func(*AuthService, context.Context) error
	}{
		{"Logout", (*AuthService).Logout},
		{"LogoutV1", (*AuthService).LogoutV1},
	} {
		t.Run(logout.name, func(t *testing.T) {
			c := newServiceTestClient(t, s.URL)
			defer c.Close()
			c.config.SessionFile = filepath.Join(t.TempDir(), "session.json")
			c.session.SelfID, c.session.Send2MeID = "123", "456"
			if err := c.persistSession(); err != nil {
				t.Fatal(err)
			}
			before, err := readSessionSnapshot(c.config.SessionFile)
			if err != nil || before.DecryptKey == "" || len(before.Cookies) == 0 {
				t.Fatalf("failed to prepare saved login: %v", err)
			}
			listener, stop := context.WithCancel(t.Context())
			defer stop()
			c.socketCancel = stop
			var changed *SessionSnapshot
			c.config.OnSessionChange = func(s SessionSnapshot) { changed = &s }
			if err := logout.run(c.Auth, t.Context()); err != nil {
				t.Fatal(err)
			}
			if c.isAuthenticated() || c.http.DecryptKey() != "" || c.jar.ZPWSek() != "" || listener.Err() == nil || changed == nil {
				t.Fatal("logout did not clear credentials, stop listener and notify application")
			}
			reloaded, err := NewClient(Config{SessionFile: c.config.SessionFile})
			if err != nil {
				t.Fatal(err)
			}
			defer reloaded.Close()
			if reloaded.isAuthenticated() {
				t.Fatal("reloaded client is still authenticated")
			}
			for name, snapshot := range map[string]SessionSnapshot{"client": c.Session(), "callback": *changed, "disk": reloaded.Session()} {
				if snapshot.SelfID != "" || snapshot.Send2MeID != "" || snapshot.DecryptKey != "" || len(snapshot.Cookies) != 0 {
					t.Errorf("%s retained account credentials", name)
				}
				if snapshot.IMEI != before.IMEI || snapshot.FirstLaunchTime != before.FirstLaunchTime {
					t.Errorf("%s changed device identity", name)
				}
			}
		})
	}
}

func TestFriendBoardControlsKeepOnlyTheirOwnPayload(t *testing.T) {
	c, err := NewClient(Config{HandlerWorkers: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	events := make(chan event.BoardUpdate, 8)
	c.Handle.OnBoardUpdate(func(_ context.Context, v event.BoardUpdate) { events <- v })
	for _, act := range []string{"pin_create", "pin_unpin", "pin_reorder", "pin_force_sync"} {
		data := `{"conversationId":"77","timestamp":123}`
		if act == "pin_force_sync" {
			data = `{"conversationIds":["77","88"]}`
		}
		frame := fmt.Sprintf(`{"controls":[{"content":{"act":%q,"data":%s}},{"content":{"act":"typing","data":{"uid":"123"}}}]}`, act, data)
		c.handleSocketFrame(ws.Frame{Cmd: 601}, []byte(frame))
		select {
		case got := <-events:
			if got.Action != act || string(got.Raw) != data {
				t.Fatalf("incorrect board event for %s: %s", act, got.Raw)
			}
		case <-time.After(time.Second):
			t.Fatalf("missed board update %s", act)
		}
	}
}

func TestFullFrameRouting(t *testing.T) {
	c, err := NewClient(Config{HandlerWorkers: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	received := make(chan string, 20)
	c.Handle.OnMessage(func(context.Context, event.Message) { received <- "Message" })
	c.Handle.OnGroupMessage(func(context.Context, event.GroupMessage) { received <- "GroupMessage" })
	c.Handle.OnGroupControl(func(context.Context, event.GroupControl) { received <- "GroupControl" })
	c.Handle.OnBoardUpdate(func(context.Context, event.BoardUpdate) { received <- "BoardUpdate" })
	c.Handle.OnPollUpdate(func(context.Context, event.PollUpdate) { received <- "PollUpdate" })
	c.Handle.OnRawFrame(func(context.Context, event.RawFrame) { received <- "RawFrame" })
	c.Handle.OnTyping(func(context.Context, event.Typing) { received <- "Typing" })
	c.Handle.OnConnected(func(context.Context, event.Connected) { received <- "end" })
	for _, tc := range []struct {
		cmd        uint16
		name, data string
	}{
		{601, "typed control as in service_test.go", `{"act":"typing","data":{"uid":"111"}}`},
		{601, "wrapped poll", `{"error_code":0,"data":{"act":"vote","data":{"pollId":123,"groupId":"1234"}}}`},
		{601, "wrapped board", `{"error_code":0,"data":{"act":"update_topic","data":{"topicId":"12","groupId":"1234"}}}`},
		{601, "poll", `{"act":"vote","data":{"pollId":123,"groupId":"1234"}}`},
		{601, "board", `{"act":"update_topic","data":{"topicId":"12","groupId":"1234"}}`},
		{601, "batch typing", `{"controls":[{"content":{"act":"typing","data":{"uid":"123"}}}]}`},
		{570, "groupMsgs", `{"groupMsgs":[{"msgId":"1","uidFrom":"123","idTo":"234","content":"hi"}]}`},
		{501, "ordinary", `{"msgs":[{"msgId":"2","uidFrom":"123","idTo":"234","content":"hi"}]}`},
	} {
		c.handleSocketFrame(ws.Frame{Cmd: tc.cmd}, []byte(tc.data))
		c.Handle.Dispatch(context.Background(), event.Connected{})
		var events []string
	loop:
		for {
			select {
			case v := <-received:
				if v == "end" {
					break loop
				}
				events = append(events, v)
			case <-time.After(time.Second):
				t.Fatal("timeout")
			}
		}
		want := map[string]string{"typed control as in service_test.go": "Typing", "wrapped poll": "PollUpdate", "wrapped board": "BoardUpdate", "poll": "PollUpdate", "board": "BoardUpdate", "batch typing": "Typing", "groupMsgs": "GroupMessage", "ordinary": "Message"}[tc.name]
		found := false
		for _, e := range events {
			if e == want {
				found = true
			}
		}
		if !found || len(events) != 2 || events[0] != "RawFrame" {
			t.Errorf("cmd=%d %s: got %v, want %s", tc.cmd, tc.name, events, want)
		}
	}
}

func TestCloseFromHandler(t *testing.T) {
	c, err := NewClient(Config{HandlerWorkers: 1})
	if err != nil {
		t.Fatal(err)
	}
	started, done := make(chan struct{}), make(chan struct{})
	c.Handle.OnMessage(func(context.Context, event.Message) { close(started); c.Close(); close(done) })
	if err := c.Handle.Dispatch(context.Background(), event.Message{}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("worker did not start")
	}
	select {
	case <-done:
		c.Handle.Wait()
	case <-time.After(500 * time.Millisecond):
		t.Error("Close still blocked after 500ms")
	}
}

func TestUploadPendingDoesNotReplay(t *testing.T) {
	var n atomic.Int64
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		fmt.Fprint(w, `{"error_code":0,"data":{"fileId":"456"}}`)
	}))
	defer s.Close()
	c := newServiceTestClient(t, s.URL)
	defer c.Close()
	start := time.Now()
	data, err := c.File.UploadAsyncChunk(context.Background(), UploadChunkReq{TargetID: "123", FileName: "tiny.bin", Content: []byte{1, 2, 3}})
	if n.Load() != 1 || !errors.Is(err, ErrUploadPending) || fieldString(data, "fileId") != "456" {
		t.Errorf("same chunk uploaded %d times, elapsed=%v, result=%s, err=%v", n.Load(), time.Since(start), data, err)
	}
}
