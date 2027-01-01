package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/internal/httpclient"
	"github.com/kami2k1/zalo-api/internal/ws"
	"github.com/kami2k1/zalo-api/model"
)

type memoryQueueCursorStore struct {
	mu      sync.Mutex
	cursors map[string]QueueCursor
	loads   []string
	saves   []string
}

func newMemoryQueueCursorStore(initial map[string]QueueCursor) *memoryQueueCursorStore {
	m := make(map[string]QueueCursor, len(initial))
	for k, v := range initial {
		m[k] = cloneQueueCursor(v)
	}
	return &memoryQueueCursorStore{cursors: m}
}

func (s *memoryQueueCursorStore) LoadQueueCursor(queueKey string) (QueueCursor, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.loads = append(s.loads, queueKey)
	cur, ok := s.cursors[queueKey]
	if !ok {
		return QueueCursor{}, false
	}
	return cloneQueueCursor(cur), true
}

func (s *memoryQueueCursorStore) SaveQueueCursor(queueKey string, cursor QueueCursor) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saves = append(s.saves, queueKey)
	if s.cursors == nil {
		s.cursors = make(map[string]QueueCursor)
	}
	s.cursors[queueKey] = cloneQueueCursor(cursor)
	return nil
}

func (s *memoryQueueCursorStore) get(queueKey string) (QueueCursor, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.cursors[queueKey]
	return cloneQueueCursor(cur), ok
}

type sentSocketFrame struct {
	cmd    uint16
	subCmd uint8
	data   map[string]any
}

func TestDefaultZPWType24AndSavedSessionMigration(t *testing.T) {
	if endpoints.DefaultZPWType != 24 || endpoints.DefaultLoginType != 24 {
		t.Fatalf("expected Desktop PC defaults 24/24, got %d/%d", endpoints.DefaultZPWType, endpoints.DefaultLoginType)
	}

	var seenZPWType string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenZPWType = r.URL.Query().Get("zpw_type")
		fmt.Fprint(w, `{"error_code":0,"data":{"groupMsgs":[]}}`)
	}))
	defer server.Close()

	// Legacy saved cookies/session.json snapshots persisted zpw_type=30 with login_type=24 or 0.
	for _, tc := range []struct {
		name      string
		loginType int
		wantType  int
	}{
		{"pc session login_type=24 migrates 30->24", 24, 24},
		{"legacy snapshot login_type=0 migrates 30->24", 0, 24},
		{"explicit web session login_type=30 stays 30", 30, 30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sessionPath := filepath.Join(t.TempDir(), "session.json")
			stale := SessionSnapshot{
				Version:        1,
				SelfID:         "10001",
				DecryptKey:     serviceTestSessionKey,
				ZPWVersion:     694,
				ZPWType:        30,
				LoginType:      tc.loginType,
				WSEndpoints:    []string{"wss://ws-pc.example/ws"},
				ServiceDomains: map[string]string{endpoints.DomainGroupCloud: server.URL},
				Cookies:        []httpclient.StoredCookie{{Name: "zpw_sek", Value: "tok", Domain: ".zalo.me", Path: "/"}},
			}
			if err := writeSessionSnapshot(sessionPath, stale); err != nil {
				t.Fatal(err)
			}

			c, err := NewClient(Config{SessionFile: sessionPath, HTTPClient: server.Client()})
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()

			snap := c.Session()
			if snap.ZPWType != tc.wantType {
				t.Fatalf("NewClient Session().ZPWType = %d, want %d", snap.ZPWType, tc.wantType)
			}
			wantWS := fmt.Sprintf("wss://ws-pc.example/ws?zpw_ver=694&zpw_type=%d", tc.wantType)
			if gotWS := c.registry.CurrentWSURL(); gotWS != wantWS {
				t.Fatalf("CurrentWSURL() = %q, want %q", gotWS, wantWS)
			}
			seenZPWType = ""
			if _, err := c.Cloud.GetRecentV2(t.Context(), map[string]any{"groupId": "g42"}); err != nil {
				t.Fatalf("GetRecentV2: %v", err)
			}
			if seenZPWType != fmt.Sprint(tc.wantType) {
				t.Fatalf("HTTP query zpw_type = %q, want %d", seenZPWType, tc.wantType)
			}
		})
	}

	// Auth.LoginSession must also auto-migrate 30 -> 24 and persist 24 to disk.
	sessionPath := filepath.Join(t.TempDir(), "migrated.json")
	c, err := NewClient(Config{SessionFile: sessionPath, HTTPClient: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	err = c.Auth.LoginSession(t.Context(), SessionSnapshot{
		SelfID:         "10002",
		DecryptKey:     serviceTestSessionKey,
		ZPWVersion:     694,
		ZPWType:        30,
		LoginType:      24,
		WSEndpoints:    []string{"wss://ws-pc.example/ws"},
		ServiceDomains: map[string]string{endpoints.DomainGroupCloud: server.URL},
		Cookies:        []httpclient.StoredCookie{{Name: "zpw_sek", Value: "tok", Domain: ".zaloapp.com", Path: "/"}},
	})
	if err != nil {
		t.Fatalf("LoginSession: %v", err)
	}
	if got := c.Session().ZPWType; got != 24 {
		t.Fatalf("in-memory ZPWType after LoginSession = %d, want 24", got)
	}
	onDisk, err := readSessionSnapshot(sessionPath)
	if err != nil {
		t.Fatal(err)
	}
	if onDisk.ZPWType != 24 {
		t.Fatalf("persisted ZPWType = %d, want 24", onDisk.ZPWType)
	}

	// Cloud /api/cm/* code=604 unwraps to ErrCloudSessionRejected, not fatal ErrSessionExpired.
	cloudErr := &APIError{ServiceCode: 12506, ErrorCode: CodeSessionInvalid, Message: "cloud session"}
	if !cloudErr.IsCloudHistory() || !errors.Is(cloudErr, ErrCloudSessionRejected) || errors.Is(cloudErr, ErrSessionExpired) {
		t.Fatalf("unexpected cloud 604 unwrap: IsCloudHistory=%v isCloud=%v isExpired=%v",
			cloudErr.IsCloudHistory(), errors.Is(cloudErr, ErrCloudSessionRejected), errors.Is(cloudErr, ErrSessionExpired))
	}
	nonCloudErr := &APIError{ServiceCode: 11134, ErrorCode: CodeSessionInvalid}
	if nonCloudErr.IsCloudHistory() || !errors.Is(nonCloudErr, ErrSessionExpired) {
		t.Fatalf("non-cloud 604 must still unwrap to ErrSessionExpired")
	}
}

func TestCloudHistoryWireParityAndStructuredDecoding(t *testing.T) {
	if MaxCloudMsgID != "9223372036854775808" {
		t.Fatalf("MaxCloudMsgID = %q, want 9223372036854775808", MaxCloudMsgID)
	}

	type captured struct {
		path    string
		zpwVer  string
		zpwType string
		nretry  string
		payload map[string]any
	}
	var reqs []captured
	responses := []string{
		// 1: GetRecentV2 with model.ID("g123") + default MaxCloudMsgID + msgIds dedup
		`{"error_code":0,"data":{"groupId":"123","groupMsgs":[{"msgId":"9007199254741501","globalMsgId":"9007199254749999","cliMsgId":"c1","msgType":"webchat","uidFrom":"200","idTo":"123","dName":"An","content":"hello","status":"2","ttl":"60000","ts":"1700000001000"}],"lastMsgId":"9007199254741501","minMsgId":"9007199254741501","maxMsgId":"9007199254741501","total":1,"isOld":1,"hasMore":1}}`,
		// 2: GetOldV2 with explicit "0" override + custom nretry=2
		`{"error_code":0,"data":{"groupId":"123","msgs":[{"msgId":"9007199254741400","cliMsgId":"c0","msgType":"webchat","uidFrom":"200","idTo":"123","content":"older","status":3,"ttl":0,"ts":1700000000000}],"lastMsgId":"9007199254741400","isOld":1,"isLastPage":1}}`,
		// 3: FetchRecentV2 for Cloud of Me with IsOA=true
		`{"error_code":0,"data":{"groupId":"999888","groupMsgs":[{"msgId":"9007199254742000","cliMsgId":"c2","msgType":"webchat","uidFrom":"0","idTo":"999888","content":"note","status":1,"ttl":3600000,"ts":"1700000002000"}],"lastMsgId":"9007199254742000","more":true}}`,
		// 4: FetchRangeV2 with MsgJump=false (OLD_TO_NEW) + IsOA=true
		`{"error_code":0,"data":{"groupId":"999888","msgs":[],"hasMore":false}}`,
		// 5: GetPath with model.ID("g123")
		`{"error_code":0,"data":{"ok":true}}`,
	}
	respIdx := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decrypt %s: %v", r.URL.Path, err)
			return
		}
		reqs = append(reqs, captured{
			path:    r.URL.Path,
			zpwVer:  r.URL.Query().Get("zpw_ver"),
			zpwType: r.URL.Query().Get("zpw_type"),
			nretry:  r.URL.Query().Get("nretry"),
			payload: p,
		})
		body := responses[respIdx]
		respIdx++
		fmt.Fprint(w, body)
	}))
	defer server.Close()

	c := newServiceTestClient(t, server.URL)
	defer c.Close()

	// 1. GetRecentV2 with model.ID("g123"), omitted globalMsgId, and []model.ID dedup list
	raw1, err := c.Cloud.GetRecentV2(t.Context(), map[string]any{
		"groupId":     model.ID("g123"),
		"localMsgIds": []model.ID{"9007199254741500", "9007199254741499"},
	})
	if err != nil {
		t.Fatalf("GetRecentV2: %v", err)
	}
	page1, err := ParseCloudHistoryPage(raw1)
	if err != nil {
		t.Fatalf("ParseCloudHistoryPage #1: %v", err)
	}
	if page1.GroupID != "123" || !page1.IsOld || !page1.HasMore || page1.IsLastPage ||
		page1.LastMsgID != "9007199254741501" || page1.MinMsgID != "9007199254741501" || page1.MaxMsgID != "9007199254741501" || page1.Total != 1 {
		t.Fatalf("unexpected page1 metadata: %+v", page1)
	}
	if len(page1.Messages) != 1 {
		t.Fatalf("page1 len(Messages) = %d, want 1", len(page1.Messages))
	}
	m1 := page1.Messages[0]
	if m1.MsgID != "9007199254741501" || m1.GlobalMsgID != "9007199254749999" || m1.Status != 2 || m1.TTL != 60000 || m1.TimestampMS != 1700000001000 || len(m1.Raw) == 0 {
		t.Fatalf("page1 message lost metadata: %+v", m1)
	}

	// 2. GetOldV2 with explicit globalMsgId="0" and nretry=2
	raw2, err := c.Cloud.GetOldV2(t.Context(), map[string]any{
		"groupId":     model.ID("g123"),
		"globalMsgId": "0",
		"nretry":      2,
	})
	if err != nil {
		t.Fatalf("GetOldV2: %v", err)
	}
	page2, err := ParseCloudHistoryPage(raw2)
	if err != nil {
		t.Fatalf("ParseCloudHistoryPage #2: %v", err)
	}
	if !page2.IsOld || !page2.IsLastPage || page2.HasMore || len(page2.Messages) != 1 || page2.Messages[0].MsgID != "9007199254741400" || page2.Messages[0].Status != 3 {
		t.Fatalf("unexpected page2: %+v", page2)
	}

	// 3. FetchRecentV2 for Cloud of Me with IsOA=true
	page3, err := c.Cloud.FetchRecentV2(t.Context(), CloudHistoryReq{
		GroupID:     model.ID("999888"),
		Count:       20,
		LocalMsgIDs: []string{"111"},
		IsOA:        true,
	})
	if err != nil {
		t.Fatalf("FetchRecentV2: %v", err)
	}
	if !page3.HasMore || page3.IsLastPage || len(page3.Messages) != 1 || page3.Messages[0].TTL != 3600000 {
		t.Fatalf("unexpected page3: %+v", page3)
	}

	// 4. FetchRangeV2 with MsgJump=false and IsOA=true
	page4, err := c.Cloud.FetchRangeV2(t.Context(), CloudHistoryReq{
		GroupID:     model.ID("999888"),
		GlobalMsgID: "9007199254742000",
		Count:       50,
		IsOA:        true,
		MsgJump:     false,
	})
	if err != nil {
		t.Fatalf("FetchRangeV2: %v", err)
	}
	if page4.HasMore || !page4.IsLastPage {
		t.Fatalf("unexpected page4: %+v", page4)
	}

	// 5. GetPath strips "g" from model.ID
	if _, err := c.Cloud.GetPath(t.Context(), map[string]any{"groupId": model.ID("g123")}); err != nil {
		t.Fatalf("GetPath: %v", err)
	}

	// Verify wire attributes on all captured requests
	if len(reqs) != 5 {
		t.Fatalf("captured %d requests, want 5", len(reqs))
	}
	for i, r := range reqs[:4] {
		if r.zpwVer != "694" || r.zpwType != "24" {
			t.Errorf("req[%d] %s common query = %s/%s, want 694/24", i, r.path, r.zpwVer, r.zpwType)
		}
		if _, leaked := r.payload["nretry"]; leaked {
			t.Errorf("req[%d] %s leaked nretry into encrypted payload: %#v", i, r.path, r.payload)
		}
	}
	if reqs[0].nretry != "0" || reqs[0].payload["groupId"] != "123" || reqs[0].payload["globalMsgId"] != MaxCloudMsgID {
		t.Errorf("req[0] wire mismatch: %+v", reqs[0])
	}
	if gotIDs, ok := reqs[0].payload["msgIds"].([]any); !ok || len(gotIDs) != 2 || gotIDs[0] != "9007199254741500" {
		t.Errorf("req[0] msgIds = %#v", reqs[0].payload["msgIds"])
	}
	if reqs[1].nretry != "2" || reqs[1].payload["groupId"] != "123" || reqs[1].payload["globalMsgId"] != "0" {
		t.Errorf("req[1] wire mismatch: %+v", reqs[1])
	}
	if reqs[2].nretry != "0" || reqs[2].payload["groupId"] != "999888" || reqs[2].payload["globalMsgId"] != MaxCloudMsgID || reqs[2].payload["isOA"] != float64(1) || reqs[2].payload["count"] != float64(20) {
		t.Errorf("req[2] Cloud of Me mismatch: %+v", reqs[2])
	}
	if reqs[3].nretry != "0" || reqs[3].payload["isOA"] != float64(1) || reqs[3].payload["msgJump"] != float64(0) || reqs[3].payload["imei"] != nil {
		t.Errorf("req[3] RangeGetV2 mismatch: %+v", reqs[3])
	}
	if reqs[4].payload["groupId"] != "123" {
		t.Errorf("req[4] GetPath groupId = %#v, want 123", reqs[4].payload["groupId"])
	}
}

func TestWSOfflineQueuesDecodingAndGroupClassification(t *testing.T) {
	c, err := NewClient(Config{HandlerWorkers: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.session.SelfID = "777"

	msgCh := make(chan event.Message, 16)
	grpCh := make(chan event.GroupMessage, 16)
	reactCh := make(chan event.Reaction, 16)
	ctrlCh := make(chan event.ControlEvent, 16)
	e2eeCh := make(chan event.E2EESignal, 16)
	callCh := make(chan event.CallSignal, 16)
	doneCh := make(chan struct{}, 1)

	c.Handle.OnMessage(func(_ context.Context, ev event.Message) { msgCh <- ev })
	c.Handle.OnGroupMessage(func(_ context.Context, ev event.GroupMessage) { grpCh <- ev })
	c.Handle.OnReaction(func(_ context.Context, ev event.Reaction) { reactCh <- ev })
	c.Handle.OnControlEvent(func(_ context.Context, ev event.ControlEvent) { ctrlCh <- ev })
	c.Handle.OnE2EESignal(func(_ context.Context, ev event.E2EESignal) { e2eeCh <- ev })
	c.Handle.OnCallSignal(func(_ context.Context, ev event.CallSignal) { callCh <- ev })
	c.Handle.OnConnected(func(context.Context, event.Connected) { doneCh <- struct{}{} })

	// 510 (1-1 offline), 710 (1-1 backup) -> Message (IsGroup=false, IsE2EE=false)
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdOfflineOneOne, SubCmd: 0}, []byte(`{"error_code":0,"data":{"msgs":[{"msgId":"m510","uidFrom":"200","idTo":"0","msgType":"webchat","content":"dm-offline","ts":"1700000001000"}],"lastActionId":"1001"}}`))
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdOfflineBackupOneOne, SubCmd: 0}, []byte(`{"msgs":[{"msgId":"m710","uidFrom":"201","idTo":"0","msgType":"webchat","content":"dm-backup","ts":1700000002000}],"lastActionId":"1002"}`))

	// 511 (group offline), 711 (group backup) -> GroupMessage (IsGroup=true, IsE2EE=false)
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdOfflineGroup, SubCmd: 0}, []byte(`{"error_code":0,"data":{"groupMsgs":[{"msgId":"m511","uidFrom":"300","idTo":"888","msgType":"webchat","content":"grp-offline","ts":1700000003000}],"lastActionId":"2001"}}`))
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdOfflineBackupGroup, SubCmd: 0}, []byte(`{"msgs":[{"msgId":"m711","uidFrom":"301","idTo":"889","msgType":"webchat","content":"grp-backup","ts":1700000004000}],"lastActionId":"2002"}`))

	// 513 (E2EE 1-1 offline) -> E2EESignal + Message (IsE2EE=true, IsGroup=false)
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdOfflineE2EEOneOne, SubCmd: 0}, []byte(`{"msgs":[{"msgId":"m513","uidFrom":"202","idTo":"0","msgType":"webchat","content":"e2ee-dm","ts":1700000005000}],"lastActionId":"3001"}`))
	// 515 (E2EE group offline) -> E2EESignal + GroupMessage (IsE2EE=true, IsGroup=true)
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdOfflineE2EEWeb, SubCmd: 0}, []byte(`{"groupMsgs":[{"msgId":"m515","uidFrom":"302","idTo":"890","msgType":"webchat","content":"e2ee-grp","ts":1700000006000}],"lastActionId":"3002"}`))

	// 610 (1-1 offline reactions + controls) -> Reaction (IsGroup=false) + ControlEvent
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdOfflineReactOneOne, SubCmd: 0}, []byte(`{"error_code":0,"data":{"reacts":[{"actionId":"a610","msgId":"m510","uidFrom":"200","idTo":"0","rIcon":"/-heart","rType":1}],"controls":[{"content":{"act":"set","act_type":"mute","data":{"toId":"200"}}}],"lastActionId":"4001"}}`))
	// 611 (group offline reactions) -> Reaction (IsGroup=true, GroupID="g888")
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdOfflineReactGroup, SubCmd: 0}, []byte(`{"error_code":0,"data":{"reacts":[{"actionId":"a611","msgId":"m511","uidFrom":"300","idTo":"888","rIcon":"/-strong","rType":1}],"lastActionId":"4002"}}`))

	// 604 (offline VoIP controls) -> CallSignal
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdOfflineVoIP, SubCmd: 0}, []byte(`{"controls":[{"content":{"act":"missed","act_type":"voip","data":{"callId":55,"callerId":"200"}}}],"lastActionId":"5001"}`))

	// 517 & 519 MUST NOT emit GroupMessage even if payload contains unrelated fields.
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdOfflineE2EESessionWeb, SubCmd: 0}, []byte(`{"eesession":[{"cmd":561}]}`))
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdOfflineAckGroup, SubCmd: 0}, []byte(`{"delivereds":[{"msgId":"x1"}]}`))

	// Barrier on single worker
	_ = c.Handle.Dispatch(t.Context(), event.Connected{})
	select {
	case <-doneCh:
	case <-time.After(2 * time.Second):
		t.Fatal("dispatcher barrier timeout")
	}

	var dms []event.Message
	for len(msgCh) > 0 {
		dms = append(dms, <-msgCh)
	}
	if len(dms) != 3 {
		t.Fatalf("got %d DMs (%+v), want 3 (510, 710, 513)", len(dms), dms)
	}
	if dms[0].MsgID != "m510" || dms[0].IsGroup || dms[0].IsE2EE || dms[0].IDTo != "777" {
		t.Errorf("510 DM mismatch: %+v", dms[0])
	}
	if dms[1].MsgID != "m710" || dms[1].IsGroup || dms[1].IsE2EE {
		t.Errorf("710 DM mismatch: %+v", dms[1])
	}
	if dms[2].MsgID != "m513" || dms[2].IsGroup || !dms[2].IsE2EE {
		t.Errorf("513 E2EE DM mismatch: %+v", dms[2])
	}

	var grps []event.GroupMessage
	for len(grpCh) > 0 {
		grps = append(grps, <-grpCh)
	}
	if len(grps) != 3 {
		t.Fatalf("got %d GroupMessages (%+v), want 3 (511, 711, 515)", len(grps), grps)
	}
	if grps[0].MsgID != "m511" || !grps[0].IsGroup || grps[0].GroupID != "g888" || grps[0].IsE2EE {
		t.Errorf("511 group mismatch: %+v", grps[0])
	}
	if grps[1].MsgID != "m711" || !grps[1].IsGroup || grps[1].GroupID != "g889" || grps[1].IsE2EE {
		t.Errorf("711 backup group mismatch: %+v", grps[1])
	}
	if grps[2].MsgID != "m515" || !grps[2].IsGroup || grps[2].GroupID != "g890" || !grps[2].IsE2EE {
		t.Errorf("515 E2EE group mismatch: %+v", grps[2])
	}

	var reacts []event.Reaction
	for len(reactCh) > 0 {
		reacts = append(reacts, <-reactCh)
	}
	if len(reacts) != 2 {
		t.Fatalf("got %d reactions, want 2 (610, 611)", len(reacts))
	}
	if reacts[0].IsGroup || reacts[0].MsgID != "m510" || reacts[0].Icon != model.ReactHeart {
		t.Errorf("610 reaction mismatch: %+v", reacts[0])
	}
	if !reacts[1].IsGroup || reacts[1].GroupID != "g888" || reacts[1].MsgID != "m511" || reacts[1].Icon != model.ReactLike {
		t.Errorf("611 group reaction mismatch: %+v", reacts[1])
	}

	if len(ctrlCh) != 1 || (<-ctrlCh).ActType != "mute" {
		t.Fatalf("expected 1 mute ControlEvent from 610")
	}
	if len(callCh) != 1 || (<-callCh).CallID != 55 {
		t.Fatalf("expected 1 CallSignal from 604")
	}
	if len(e2eeCh) != 4 {
		t.Fatalf("expected 4 E2EESignal events (513, 515, 517, 519), got %d", len(e2eeCh))
	}
}

func TestWSOfflinePaginationCursorStoreBackupSwapAndOverflow(t *testing.T) {
	store := newMemoryQueueCursorStore(map[string]QueueCursor{
		"511_0": {LastActionID: "8000", PreIDs: []model.ID{"7998", "7999"}},
		"710_0": {LastActionID: "9500", PreIDs: []model.ID{"9499"}},
		"610_0": {LastActionID: "6000"},
	})
	c, err := NewClient(Config{HandlerWorkers: 1, AutoAckQueue: true, QueueCursorStore: store})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	var sentMu sync.Mutex
	var sent []sentSocketFrame
	c.sendSocketHook = func(cmd uint16, subCmd uint8, data any) {
		sentMu.Lock()
		defer sentMu.Unlock()
		m, _ := data.(map[string]any)
		sent = append(sent, sentSocketFrame{cmd: cmd, subCmd: subCmd, data: m})
	}

	overflowCh := make(chan event.QueueOverflow, 4)
	c.Handle.OnQueueOverflow(func(_ context.Context, ev event.QueueOverflow) { overflowCh <- ev })

	// 1. AUTHEN triggers initial pulls using persisted cursors + bk_cmds swap ("510_0" -> "710_0" because 510_0 has no cursor while 710_0 has 9500).
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdAuthen, SubCmd: 1}, []byte(`{
		"error_code": 0,
		"data": {
			"qCmds": [{"cmd": 510, "subCmd": 0}, {"cmd": 511, "subCmd": 0}, {"cmd": 518, "subCmd": 0}],
			"ctrl_qCmds": [{"cmd": 610, "subCmd": 0}],
			"bk_cmds": {"510_0": "710_0", "511_0": {"cmd": 711, "subCmd": 0}}
		}
	}`))

	if len(sent) != 4 {
		t.Fatalf("expected 4 initial offline pull requests, got %d: %+v", len(sent), sent)
	}
	// 510_0 swapped to 710_0 with persisted lastId=9500
	if sent[0].cmd != 710 || sent[0].subCmd != 0 || sent[0].data["first"] != true || sent[0].data["lastId"] != model.ID("9500") {
		t.Errorf("backup swap req[0] mismatch: %+v", sent[0])
	}
	// 511_0 already had cursor 8000, so it stays on 511_0 with persisted preIds
	if sent[1].cmd != 511 || sent[1].data["lastId"] != model.ID("8000") || !reflect.DeepEqual(sent[1].data["preIds"], []model.ID{"7998", "7999"}) {
		t.Errorf("persisted 511_0 req[1] mismatch: %+v", sent[1])
	}
	// 518_0 is none_ids_queue -> lastId="1", preIds=[]
	if sent[2].cmd != 518 || sent[2].data["lastId"] != model.ID("1") {
		t.Errorf("518_0 req[2] mismatch: %+v", sent[2])
	}
	// 610_0 uses persisted cursor 6000
	if sent[3].cmd != 610 || sent[3].data["lastId"] != model.ID("6000") {
		t.Errorf("610_0 req[3] mismatch: %+v", sent[3])
	}

	sent = nil

	// 2. data.more == 1 pagination loop on 511_0 + overflow event on evict == 1 (NO bogus 518/519 ACK!)
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdOfflineGroup, SubCmd: 0}, []byte(`{
		"groupMsgs": [{"msgId": "g1", "uidFrom": "1", "idTo": "99", "content": "p1", "ts": 1000}],
		"queueStatus": {"511_0": {"evict": 1, "lastId": "8100", "ids": ["8099", "8100"]}},
		"lastActionId": "8100",
		"more": 1
	}`))
	if len(sent) != 1 || sent[0].cmd != 511 || sent[0].subCmd != 0 || sent[0].data["first"] != false || sent[0].data["lastId"] != model.ID("8100") {
		t.Fatalf("expected single pagination follow-up on 511_0 (no bogus ACK), got %+v", sent)
	}
	if !reflect.DeepEqual(sent[0].data["preIds"], []model.ID{"7998", "7999", "8099", "8100"}) {
		t.Errorf("follow-up preIds = %#v", sent[0].data["preIds"])
	}

	select {
	case ov := <-overflowCh:
		if ov.Cmd != ws.CmdOfflineGroup || !ov.IsGroup || !slices.Equal(ov.Queues, []string{"511_0"}) {
			t.Fatalf("unexpected QueueOverflow event: %+v", ov)
		}
	case <-time.After(time.Second):
		t.Fatal("expected QueueOverflow event on evict=1")
	}

	// Page 2 with more=true advances to 8200
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdOfflineGroup, SubCmd: 0}, []byte(`{
		"groupMsgs": [{"msgId": "g2", "uidFrom": "1", "idTo": "99", "content": "p2", "ts": 2000}],
		"lastActionId": "8200",
		"more": true
	}`))
	if len(sent) != 2 || sent[1].data["first"] != false || sent[1].data["lastId"] != model.ID("8200") {
		t.Fatalf("expected page 2 follow-up lastId=8200, got %+v", sent)
	}

	// Page 3 with more=0 terminates pagination and persists final cursor 8300
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdOfflineGroup, SubCmd: 0}, []byte(`{
		"groupMsgs": [{"msgId": "g3", "uidFrom": "1", "idTo": "99", "content": "p3", "ts": 3000}],
		"lastActionId": "8300",
		"more": 0
	}`))
	if len(sent) != 2 {
		t.Fatalf("pagination did not stop on more=0: %+v", sent)
	}
	if cur, ok := store.get("511_0"); !ok || cur.LastActionID != "8300" {
		t.Fatalf("persisted cursor for 511_0 = %+v (ok=%v), want 8300", cur, ok)
	}
	if cur, ok := c.QueueCursor("511_0"); !ok || cur.LastActionID != "8300" {
		t.Fatalf("Client.QueueCursor(511_0) = %+v (ok=%v), want 8300", cur, ok)
	}

	// 3. Stale repeated cursor with more=1 must stop after maxRepeatedOfflineCursor to prevent infinite loops.
	sent = nil
	for i := 0; i < 6; i++ {
		c.handleSocketFrame(ws.Frame{Cmd: ws.CmdOfflineReactOneOne, SubCmd: 0}, []byte(`{"reacts":[],"lastActionId":"6050","more":1}`))
	}
	if len(sent) != maxRepeatedOfflineCursor {
		t.Fatalf("repeated stale cursor sent %d follow-ups, want %d", len(sent), maxRepeatedOfflineCursor)
	}

	// 4. SetQueueCursorStore replaces the store cleanly after NewClient.
	store2 := newMemoryQueueCursorStore(map[string]QueueCursor{
		"510_0": {LastActionID: "123456"},
	})
	c.SetQueueCursorStore(store2)
	if cur, ok := c.QueueCursor("510_0"); !ok || cur.LastActionID != "123456" {
		t.Fatalf("SetQueueCursorStore did not load 510_0: %+v ok=%v", cur, ok)
	}
}

func TestWSOfflineAckCommands557And558(t *testing.T) {
	c, err := NewClient(Config{HandlerWorkers: 1, AutoAckQueue: true})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	var sent []sentSocketFrame
	c.sendSocketHook = func(cmd uint16, subCmd uint8, data any) {
		m, _ := data.(map[string]any)
		sent = append(sent, sentSocketFrame{cmd: cmd, subCmd: subCmd, data: m})
	}

	// 518 (1-1 offline ACK queue) with 7 items -> chunks of 5 and 2 sent via cmd 557 (CmdAckOneOne).
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdOfflineAckOneOne, SubCmd: 0}, []byte(`{
		"delivereds": [{"msgId":"1"},{"msgId":"2"},{"msgId":"3"},{"msgId":"4"},{"msgId":"5"},{"msgId":"6"},{"msgId":"7"}]
	}`))
	if len(sent) != 2 {
		t.Fatalf("expected 2 ACK chunks for 518, got %d: %+v", len(sent), sent)
	}
	for i, wantLen := range []int{5, 2} {
		if sent[i].cmd != ws.CmdAckOneOne {
			t.Errorf("chunk %d cmd = %d, want %d (557)", i, sent[i].cmd, ws.CmdAckOneOne)
		}
		inner := sent[i].data["data"].(map[string]any)
		delivereds := inner["delivereds"].([]any)
		if len(delivereds) != wantLen {
			t.Errorf("chunk %d len(delivereds) = %d, want %d", i, len(delivereds), wantLen)
		}
	}

	sent = nil
	// 519 (group offline ACK queue) with 6 items -> chunks of 5 and 1 sent via cmd 558 (CmdAckGroup).
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdOfflineAckGroup, SubCmd: 0}, []byte(`{
		"delivereds": [{"msgId":"g1"},{"msgId":"g2"},{"msgId":"g3"},{"msgId":"g4"},{"msgId":"g5"},{"msgId":"g6"}]
	}`))
	if len(sent) != 2 || sent[0].cmd != ws.CmdAckGroup || sent[1].cmd != ws.CmdAckGroup {
		t.Fatalf("expected 2 chunks on cmd 558 for 519, got %+v", sent)
	}

	sent = nil
	// Inbound 557/558 server ACK responses must NOT trigger reverse 518/519 ACKs.
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdAckOneOne, SubCmd: 0}, []byte(`{"delivereds":[{"msgId":"1"}]}`))
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdAckGroup, SubCmd: 0}, []byte(`{"delivereds":[{"msgId":"g1"}]}`))
	if len(sent) != 0 {
		t.Fatalf("inbound 557/558 unexpectedly triggered outbound frames: %+v", sent)
	}
}

func TestWSOfflineEndToEndOverTLSWebSocket(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	var dialZPWType string
	var dmPulls []map[string]any
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dialZPWType = r.URL.Query().Get("zpw_type")
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{"chat.zalo.me"}})
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.CloseNow()

		send := func(cmd uint16, subCmd uint8, body string) error {
			return conn.Write(ctx, websocket.MessageBinary, ws.EncodeFrame(ws.Frame{Version: 1, Cmd: cmd, SubCmd: subCmd, Body: []byte(body)}))
		}
		// Send AUTHEN with 510_0 and 611_0 queues
		if err := send(ws.CmdAuthen, 1, `{"key":"MDEyMzQ1Njc4OWFiY2RlZg==","data":{"error_code":0,"data":{"qCmds":[{"cmd":510,"subCmd":0}],"ctrl_qCmds":[{"cmd":611,"subCmd":0}]}}}`); err != nil {
			t.Error(err)
			return
		}

		// Handle initial 510_0 pull (page 1 -> more=1), 611_0 pull, and follow-up 510_0 pull (page 2 -> more=0)
		for handled := 0; handled < 3; {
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
			handled++
			var body map[string]any
			_ = json.Unmarshal(f.Body, &body)
			switch f.Cmd {
			case ws.CmdOfflineOneOne:
				dmPulls = append(dmPulls, body)
				if len(dmPulls) == 1 {
					_ = send(ws.CmdOfflineOneOne, 0, `{"msgs":[{"msgId":"dm1","uidFrom":"500","idTo":"0","msgType":"webchat","content":"page1","ts":1700000001000}],"lastActionId":"501","more":1}`)
				} else {
					_ = send(ws.CmdOfflineOneOne, 0, `{"msgs":[{"msgId":"dm2","uidFrom":"500","idTo":"0","msgType":"webchat","content":"page2","ts":1700000002000}],"lastActionId":"502","more":0}`)
				}
			case ws.CmdOfflineReactGroup:
				_ = send(ws.CmdOfflineReactGroup, 0, `{"reactGroups":[{"actionId":"r1","msgId":"gm1","uidFrom":"600","idTo":"700","rIcon":"/-heart","rType":1}],"lastActionId":"601","more":0}`)
			default:
				t.Errorf("unexpected client WS cmd %d", f.Cmd)
			}
		}
		_, _, _ = conn.Read(ctx)
	}))
	defer server.Close()

	store := newMemoryQueueCursorStore(map[string]QueueCursor{
		"510_0": {LastActionID: "500"},
	})
	c, err := NewClient(Config{
		HTTPClient:       server.Client(),
		HandlerWorkers:   1,
		QueueCursorStore: store,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.session.SelfID = "999"
	c.registry.RestoreServiceMap([]string{"wss" + strings.TrimPrefix(server.URL, "https")}, nil)
	c.authenticated = true

	gotDMs := make(chan model.ID, 4)
	gotReacts := make(chan event.Reaction, 4)
	c.Handle.OnMessage(func(_ context.Context, ev event.Message) { gotDMs <- ev.MsgID })
	c.Handle.OnReaction(func(_ context.Context, ev event.Reaction) { gotReacts <- ev })

	done := make(chan error, 1)
	go func() { done <- c.Listen(ctx) }()

	var seenIDs []model.ID
	for len(seenIDs) < 2 {
		select {
		case id := <-gotDMs:
			seenIDs = append(seenIDs, id)
		case <-ctx.Done():
			t.Fatalf("timed out waiting for offline DMs, got %v", seenIDs)
		}
	}
	var react event.Reaction
	select {
	case react = <-gotReacts:
	case <-ctx.Done():
		t.Fatal("timed out waiting for 611 group reaction")
	}

	cancel()
	if err := <-done; err != nil && !errors.Is(err, context.Canceled) {
		t.Fatalf("Listen error: %v", err)
	}

	if dialZPWType != "24" {
		t.Fatalf("WS dial zpw_type = %q, want 24", dialZPWType)
	}
	if !slices.Equal(seenIDs, []model.ID{"dm1", "dm2"}) {
		t.Fatalf("offline DM IDs = %v, want [dm1 dm2]", seenIDs)
	}
	if !react.IsGroup || react.GroupID != "g700" || react.MsgID != "gm1" {
		t.Fatalf("unexpected 611 reaction: %+v", react)
	}
	if len(dmPulls) != 2 || dmPulls[0]["first"] != true || dmPulls[0]["lastId"] != "500" || dmPulls[1]["first"] != false || dmPulls[1]["lastId"] != "501" {
		t.Fatalf("unexpected 510 pull sequence: %#v", dmPulls)
	}
	if cur, ok := store.get("510_0"); !ok || cur.LastActionID != "502" {
		t.Fatalf("final 510_0 cursor = %+v (ok=%v), want 502", cur, ok)
	}
	if cur, ok := store.get("611_0"); !ok || cur.LastActionID != "601" {
		t.Fatalf("final 611_0 cursor = %+v (ok=%v), want 601", cur, ok)
	}
}
