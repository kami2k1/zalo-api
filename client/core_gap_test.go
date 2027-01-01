package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/internal/crypto"
	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/internal/ws"
	"github.com/kami2k1/zalo-api/model"
)

func TestCoreGap1_PollAddOptionPCWireFormat(t *testing.T) {
	var seen []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/poll/option/add" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		payload, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decrypt params: %v", err)
			return
		}
		seen = append(seen, payload)
		fmt.Fprint(w, `{"error_code":0,"data":{"poll_id":777,"question":"Lunch?"}}`)
	}))
	defer server.Close()

	c := newServiceTestClient(t, server.URL)
	defer c.Close()

	poll, err := c.Poll.AddOption(t.Context(), 777, "Pho")
	if err != nil || poll.PollID != 777 {
		t.Fatalf("AddOption: poll=%+v err=%v", poll, err)
	}
	if _, err := c.Poll.AddOptions(t.Context(), 777, []PollNewOption{
		{Content: "Bun Cha", Voted: true},
		{Content: "Com Tam", Voted: false},
	}, []int64{10, 20}); err != nil {
		t.Fatalf("AddOptions: %v", err)
	}
	if len(seen) != 2 {
		t.Fatalf("requests=%d, want 2", len(seen))
	}
	// First call: AddOption compatibility wrapper sends PC new_options JSON array + voted_option_ids.
	p0 := seen[0]
	if _, hasLegacy := p0["option"]; hasLegacy {
		t.Fatalf("legacy option key must not be sent: %#v", p0)
	}
	if p0["poll_id"] != float64(777) {
		t.Errorf("poll_id=%v, want 777", p0["poll_id"])
	}
	if got, _ := p0["new_options"].(string); got != `[{"content":"Pho","voted":true}]` {
		t.Errorf("new_options=%q, want PC JSON array string", got)
	}
	if voted, ok := p0["voted_option_ids"].([]any); !ok || len(voted) != 0 {
		t.Errorf("voted_option_ids=%#v, want empty JSON array", p0["voted_option_ids"])
	}
	// Second call: AddOptions preserves multi-option array and existing votes.
	p1 := seen[1]
	if got, _ := p1["new_options"].(string); got != `[{"content":"Bun Cha","voted":true},{"content":"Com Tam","voted":false}]` {
		t.Errorf("AddOptions new_options=%q", got)
	}
	if !reflect.DeepEqual(p1["voted_option_ids"], []any{float64(10), float64(20)}) {
		t.Errorf("AddOptions voted_option_ids=%#v", p1["voted_option_ids"])
	}
}

func TestCoreGap2_DeleteMessagePCWireFormat(t *testing.T) {
	var gotPath string
	var gotPayload map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.Method + " " + r.URL.Path
		var err error
		gotPayload, err = encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decrypt params: %v", err)
			return
		}
		fmt.Fprint(w, `{"error_code":0,"data":{"status":1}}`)
	}))
	defer server.Close()

	c := newServiceTestClient(t, server.URL)
	defer c.Close()
	c.session.SelfID = "100"

	// 1-1 delete own message (existing minimal struct fields).
	if _, err := c.Message.Delete(t.Context(), DeleteMsgReq{
		ToUID: "200", MsgID: "9001", CliMsgID: "c9001", OnlyMe: 1,
	}); err != nil {
		t.Fatalf("Message.Delete own: %v", err)
	}
	if gotPath != "POST /api/message/delete" {
		t.Fatalf("route=%q", gotPath)
	}
	if _, hasOld := gotPayload["msgId"]; hasOld {
		t.Errorf("unexpected top-level msgId: %#v", gotPayload)
	}
	if gotPayload["toid"] != "200" || gotPayload["cliMsgId"] == "c9001" || gotPayload["cliMsgId"] == "" || gotPayload["cliMsgId"] == nil || gotPayload["onlyMe"] != float64(1) {
		t.Errorf("unexpected 1-1 outer payload: %#v", gotPayload)
	}
	wantOwn := []any{map[string]any{"cliMsgId": "c9001", "globalMsgId": "9001", "ownerId": "100", "destId": "200"}}
	if !reflect.DeepEqual(gotPayload["msgs"], wantOwn) {
		t.Errorf("1-1 own msgs=%#v, want %#v", gotPayload["msgs"], wantOwn)
	}

	// 1-1 delete peer's message -> PC swaps destId to selfID when ownerId != selfID.
	if _, err := c.Message.Delete(t.Context(), DeleteMsgReq{
		ToUID: "200", MsgID: "9002", CliMsgID: "c9002", OwnerID: "200", OnlyMe: 1, ClientID: "req1",
	}); err != nil {
		t.Fatalf("Message.Delete peer: %v", err)
	}
	wantPeer := []any{map[string]any{"cliMsgId": "c9002", "globalMsgId": "9002", "ownerId": "200", "destId": "100"}}
	if gotPayload["cliMsgId"] != "req1" || !reflect.DeepEqual(gotPayload["msgs"], wantPeer) {
		t.Errorf("1-1 peer delete=%#v, want msgs=%#v", gotPayload, wantPeer)
	}

	// Group admin delete (onlyMe=0) with multi-item Msgs array.
	if _, err := c.Group.DeleteMsg(t.Context(), GroupDeleteMsgReq{
		GroupID: "g555", OnlyMe: 0, ClientID: "greq1",
		Msgs: []DeleteMsgItem{
			{CliMsgID: "gc1", GlobalMsgID: "gm1", OwnerID: "300", DestID: "g555"},
			{CliMsgID: "gc2", GlobalMsgID: "gm2", OwnerID: "0"},
		},
	}); err != nil {
		t.Fatalf("Group.DeleteMsg: %v", err)
	}
	if gotPath != "POST /api/group/deletemsg" {
		t.Fatalf("route=%q", gotPath)
	}
	wantGroup := []any{
		map[string]any{"cliMsgId": "gc1", "globalMsgId": "gm1", "ownerId": "300", "destId": "555"},
		map[string]any{"cliMsgId": "gc2", "globalMsgId": "gm2", "ownerId": "100", "destId": "555"},
	}
	if gotPayload["grid"] != "555" || gotPayload["cliMsgId"] != "greq1" || gotPayload["onlyMe"] != float64(0) || !reflect.DeepEqual(gotPayload["msgs"], wantGroup) {
		t.Errorf("group delete payload=%#v", gotPayload)
	}
}

func TestCoreGap3_SendPhotoAlbumAndOriginalFields(t *testing.T) {
	var payloads []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var raw string
		if r.URL.Query().Has("params") {
			raw = r.URL.Query().Get("params")
		} else {
			_ = r.ParseForm()
			raw = r.Form.Get("params")
		}
		plain, err := crypto.DecryptSessionString(raw, serviceTestSessionKey)
		if err != nil {
			t.Errorf("decrypt %s: %v", r.URL.Path, err)
			return
		}
		var m map[string]any
		if err := json.Unmarshal(plain, &m); err != nil {
			t.Errorf("unmarshal %s: %v", r.URL.Path, err)
			return
		}
		payloads = append(payloads, m)
		fmt.Fprint(w, `{"error_code":0,"data":{"msgId":"m1","normalUrl":"https://img.example/n.jpg","photoId":"77"}}`)
	}))
	defer server.Close()

	c := newServiceTestClient(t, server.URL)
	defer c.Close()

	// SendPhotoOriginal with full album grouping & IsOriginal.
	if _, err := c.File.SendPhotoOriginal(t.Context(), SendPhotoReq{
		TargetID:         "g42",
		IsGroup:          true,
		PhotoID:          "77",
		ClientID:         "101",
		NormalURL:        "https://img.example/n.jpg",
		GroupLayoutID:    99887766,
		TotalItemInGroup: 3,
		IDInGroup:        0,
		IsGroupLayout:    true,
		SkeletonLayout:   `[{"w":100,"h":100}]`,
		IsOriginal:       true,
	}); err != nil {
		t.Fatalf("SendPhotoOriginal: %v", err)
	}
	p0 := payloads[0]
	if p0["groupLayoutId"] != float64(99887766) ||
		p0["totalItemInGroup"] != float64(3) ||
		p0["idInGroup"] != float64(0) ||
		p0["isGroupLayout"] != float64(1) ||
		p0["skeletonLayout"] != `[{"w":100,"h":100}]` ||
		p0["extMsgProp"] != `{"groupMediaMsg":{"groupLayoutId":99887766}}` ||
		p0["is_original"] != float64(1) ||
		p0["jcp"] != `{"is_original":1}` {
		t.Fatalf("SendPhotoOriginal album/original payload=%#v", p0)
	}

	// SendPhotoDirect with explicit ExtMsgProp & album fields.
	if _, err := c.File.SendPhotoDirect(t.Context(), SendPhotoReq{
		TargetID:         "200",
		ClientID:         "102",
		FileName:         "a.png",
		Content:          []byte("png"),
		GroupLayoutID:    554433,
		TotalItemInGroup: 2,
		IDInGroup:        1,
		IsGroupLayout:    true,
		ExtMsgProp:       `{"custom":1}`,
		IsOriginal:       true,
	}); err != nil {
		t.Fatalf("SendPhotoDirect: %v", err)
	}
	p1 := payloads[1]
	if p1["groupLayoutId"] != float64(554433) ||
		p1["totalItemInGroup"] != float64(2) ||
		p1["idInGroup"] != float64(1) ||
		p1["isGroupLayout"] != float64(1) ||
		p1["extMsgProp"] != `{"custom":1}` ||
		p1["is_original"] != float64(1) ||
		p1["jcp"] != `{"is_original":1}` {
		t.Fatalf("SendPhotoDirect album/original payload=%#v", p1)
	}

	// Plain single photo omits all album/original fields (backward compat).
	if _, err := c.File.SendPhotoOriginal(t.Context(), SendPhotoReq{
		TargetID:  "200",
		PhotoID:   "78",
		ClientID:  "103",
		NormalURL: "https://img.example/single.jpg",
	}); err != nil {
		t.Fatalf("SendPhotoOriginal single: %v", err)
	}
	p2 := payloads[2]
	for _, k := range []string{"groupLayoutId", "totalItemInGroup", "idInGroup", "isGroupLayout", "skeletonLayout", "extMsgProp", "is_original", "jcp"} {
		if _, exists := p2[k]; exists {
			t.Errorf("single photo unexpectedly included %q: %#v", k, p2)
		}
	}
}

func TestCoreGap4_QuoteStylesTextPropertyUrgency(t *testing.T) {
	var payloads []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decrypt: %v", err)
			return
		}
		payloads = append(payloads, p)
		fmt.Fprint(w, `{"error_code":0,"data":{"msgId":"q1"}}`)
	}))
	defer server.Close()

	c := newServiceTestClient(t, server.URL)
	defer c.Close()

	qRef := model.QuoteRef{OwnerUID: "9", MsgID: "11", CliMsgID: "c11", CliMsgType: 1, Timestamp: 1000, Text: "orig"}
	if _, err := c.Message.Quote(t.Context(), SendQuoteReq{
		ToUID:   "200",
		Text:    "bold urgent reply",
		Quote:   qRef,
		Styles:  []model.StyleSpan{{Start: 0, Len: 4, Style: "b"}},
		Urgency: model.UrgencyUrgent,
	}); err != nil {
		t.Fatalf("Message.Quote styles: %v", err)
	}
	if _, err := c.Message.Quote(t.Context(), SendQuoteReq{
		ToUID:        "200",
		Text:         "raw prop reply",
		Quote:        qRef,
		TextProperty: `{"styles":[{"start":0,"len":3,"st":"i"}],"ver":0}`,
	}); err != nil {
		t.Fatalf("Message.Quote textProperty: %v", err)
	}
	if _, err := c.Group.Quote(t.Context(), GroupQuoteReq{
		GroupID:  "g42",
		Text:     "group styled urgent reply",
		Quote:    qRef,
		Styles:   []model.StyleSpan{{Start: 0, Len: 5, Style: "u"}},
		Urgency:  model.UrgencyImportant,
		Mentions: []model.Mention{{UID: "9", Offset: 0, Length: 5, Type: 0}},
	}); err != nil {
		t.Fatalf("Group.Quote styles: %v", err)
	}
	if _, err := c.Group.Quote(t.Context(), GroupQuoteReq{
		GroupID:      "g42",
		Text:         "group raw prop",
		Quote:        qRef,
		TextProperty: `{"styles":[{"start":0,"len":5,"st":"b"}],"ver":0}`,
	}); err != nil {
		t.Fatalf("Group.Quote textProperty: %v", err)
	}

	if payloads[0]["textProperties"] != `{"styles":[{"start":0,"len":4,"st":"b"}],"ver":0}` {
		t.Errorf("1-1 textProperties=%v", payloads[0]["textProperties"])
	}
	if !reflect.DeepEqual(payloads[0]["metaData"], map[string]any{"urgency": float64(2)}) {
		t.Errorf("1-1 metaData=%#v", payloads[0]["metaData"])
	}
	if payloads[1]["textProperties"] != `{"styles":[{"start":0,"len":3,"st":"i"}],"ver":0}` {
		t.Errorf("1-1 raw textProperties=%v", payloads[1]["textProperties"])
	}
	if _, hasMeta := payloads[1]["metaData"]; hasMeta {
		t.Errorf("normal urgency should omit metaData: %#v", payloads[1]["metaData"])
	}
	if payloads[2]["textProperties"] != `{"styles":[{"start":0,"len":5,"st":"u"}],"ver":0}` {
		t.Errorf("group textProperties=%v", payloads[2]["textProperties"])
	}
	if !reflect.DeepEqual(payloads[2]["metaData"], map[string]any{"urgency": float64(1)}) {
		t.Errorf("group metaData=%#v", payloads[2]["metaData"])
	}
	if payloads[3]["textProperties"] != `{"styles":[{"start":0,"len":5,"st":"b"}],"ver":0}` {
		t.Errorf("group raw textProperties=%v", payloads[3]["textProperties"])
	}
}

func TestCoreGap5_GroupCreateAllowsEmptyName(t *testing.T) {
	var payloads []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decrypt: %v", err)
			return
		}
		payloads = append(payloads, p)
		fmt.Fprint(w, `{"error_code":0,"data":{"groupId":"g700","name":""}}`)
	}))
	defer server.Close()

	c := newServiceTestClient(t, server.URL)
	defer c.Close()

	// Empty name allowed with nameChanged forced to 0.
	info, err := c.Group.Create(t.Context(), CreateGroupReq{
		Name:        "",
		NameChanged: true,
		MemberIDs:   []model.ID{"10", "20"},
		MemberTypes: []int{-1, -1},
		ClientID:    "c1",
	})
	if err != nil || info.GroupID != "g700" {
		t.Fatalf("empty name Create failed: info=%+v err=%v", info, err)
	}
	if payloads[0]["gname"] != "" || payloads[0]["nameChanged"] != float64(0) {
		t.Errorf("unnamed create payload=%#v", payloads[0])
	}

	// Non-empty name with NameChanged=true sends nameChanged=1.
	if _, err := c.Group.Create(t.Context(), CreateGroupReq{
		Name:        "Core Team",
		NameChanged: true,
		MemberIDs:   []model.ID{"10"},
	}); err != nil {
		t.Fatalf("named Create failed: %v", err)
	}
	if payloads[1]["gname"] != "Core Team" || payloads[1]["nameChanged"] != float64(1) {
		t.Errorf("named create payload=%#v", payloads[1])
	}
}

func TestCoreGap6_GroupBatchMemberPartialErrors(t *testing.T) {
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, body)
	}))
	defer server.Close()

	c := newServiceTestClient(t, server.URL)
	defer c.Close()

	// 1) error_code == 0 with errorMembers & error_data (including "0" success bucket).
	body = `{"error_code":0,"data":{"errorMembers":["u2"],"error_data":{"0":["u1"],"165":["u2"],"262":["u3"]}}}`
	batchCalls := []struct {
		name       string
		cmd        int
		callErr    func() error
		callResult func() (*GroupBatchMemberResult, error)
	}{
		{"Invite", 12444,
			func() error {
				return c.Group.Invite(t.Context(), GroupInviteReq{GroupID: "g1", UIDs: []model.ID{"u1", "u2", "u3"}})
			},
			func() (*GroupBatchMemberResult, error) {
				return c.Group.InviteWithResult(t.Context(), GroupInviteReq{GroupID: "g1", UIDs: []model.ID{"u1", "u2", "u3"}})
			},
		},
		{"Kick", 11187,
			func() error { return c.Group.Kick(t.Context(), "g1", []model.ID{"u2"}) },
			func() (*GroupBatchMemberResult, error) {
				return c.Group.KickWithResult(t.Context(), "g1", []model.ID{"u2"})
			},
		},
		{"AddAdmins", 11814,
			func() error { return c.Group.AddAdmins(t.Context(), "g1", []model.ID{"u2"}) },
			func() (*GroupBatchMemberResult, error) {
				return c.Group.AddAdminsWithResult(t.Context(), "g1", []model.ID{"u2"})
			},
		},
		{"RemoveAdmins", 11815,
			func() error { return c.Group.RemoveAdmins(t.Context(), "g1", []model.ID{"u2"}) },
			func() (*GroupBatchMemberResult, error) {
				return c.Group.RemoveAdminsWithResult(t.Context(), "g1", []model.ID{"u2"})
			},
		},
		{"AddBlockedMembers", 11812,
			func() error { return c.Group.AddBlockedMembers(t.Context(), "g1", []model.ID{"u2"}) },
			func() (*GroupBatchMemberResult, error) {
				return c.Group.AddBlockedMembersWithResult(t.Context(), "g1", []model.ID{"u2"})
			},
		},
		{"RemoveBlockedMembers", 11813,
			func() error { return c.Group.RemoveBlockedMembers(t.Context(), "g1", []model.ID{"u2"}) },
			func() (*GroupBatchMemberResult, error) {
				return c.Group.RemoveBlockedMembersWithResult(t.Context(), "g1", []model.ID{"u2"})
			},
		},
	}
	for _, tc := range batchCalls {
		res, err := tc.callResult()
		if err != nil {
			t.Fatalf("%sWithResult err=%v", tc.name, err)
		}
		if !res.HasErrors() || res.MemberErrors["u2"] != 165 || res.MemberErrors["u3"] != 262 {
			t.Errorf("%sWithResult unexpected result: %+v", tc.name, res)
		}
		if _, hasZero := res.ErrorData["0"]; hasZero {
			t.Errorf("%sWithResult should exclude success bucket 0: %+v", tc.name, res.ErrorData)
		}
		err = tc.callErr()
		var batchErr *BatchMemberError
		if !errors.As(err, &batchErr) || batchErr.ServiceCode != tc.cmd || batchErr.MemberErrors["u2"] != 165 {
			t.Errorf("%s expected BatchMemberError(cmd=%d), got %v", tc.name, tc.cmd, err)
		}
	}

	// 2) ReviewPendingMembers per-UID error map on error_code == 0 (0=success, 166=error).
	body = `{"error_code":0,"data":{"u1":0,"u2":166}}`
	revRes, err := c.Group.ReviewPendingMembersWithResult(t.Context(), "g1", []model.ID{"u1", "u2"}, true)
	if err != nil || !revRes.HasErrors() || revRes.MemberErrors["u2"] != 166 || len(revRes.ErrorMembers) != 1 {
		t.Fatalf("ReviewPendingMembersWithResult: res=%+v err=%v", revRes, err)
	}
	var revErr *BatchMemberError
	if err := c.Group.ReviewPendingMembers(t.Context(), "g1", []model.ID{"u1", "u2"}, true); !errors.As(err, &revErr) || revErr.ServiceCode != 10065 || revErr.MemberErrors["u2"] != 166 {
		t.Fatalf("ReviewPendingMembers expected BatchMemberError, got %v", err)
	}

	// 3) Clean success returns nil error and HasErrors()==false.
	body = `{"error_code":0,"data":{"u1":0}}`
	if err := c.Group.ReviewPendingMembers(t.Context(), "g1", []model.ID{"u1"}, true); err != nil {
		t.Fatalf("clean ReviewPendingMembers err=%v", err)
	}
	body = `{"error_code":0,"data":{"errorMembers":[],"error_data":{"0":["u1"]}}}`
	if err := c.Group.Invite(t.Context(), GroupInviteReq{GroupID: "g1", UIDs: []model.ID{"u1"}}); err != nil {
		t.Fatalf("clean Invite err=%v", err)
	}
}

func TestCoreGap7_GroupGetInfoPage(t *testing.T) {
	var payloads []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decrypt: %v", err)
			return
		}
		payloads = append(payloads, p)
		fmt.Fprint(w, `{"error_code":0,"data":{"groupId":"g987","name":"BigGroup","totalMember":250}}`)
	}))
	defer server.Close()

	c := newServiceTestClient(t, server.URL)
	defer c.Close()

	if _, err := c.Group.GetInfoPage(t.Context(), "g987", 3, 50); err != nil {
		t.Fatalf("GetInfoPage: %v", err)
	}
	if _, err := c.Group.GetInfo(t.Context(), "g987"); err != nil {
		t.Fatalf("GetInfo: %v", err)
	}
	if payloads[0]["mpage"] != float64(3) || payloads[0]["mcount"] != float64(50) {
		t.Errorf("GetInfoPage payload=%#v", payloads[0])
	}
	if payloads[1]["mpage"] != float64(1) || payloads[1]["mcount"] != float64(100) {
		t.Errorf("GetInfo default payload=%#v", payloads[1])
	}
}

func TestCoreGap8AndP107_ControlAndOfflineE2EERouting(t *testing.T) {
	c, err := NewClient(Config{HandlerWorkers: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	rawCh := make(chan event.RawFrame, 32)
	ctrlCh := make(chan event.ControlEvent, 32)
	syncCh := make(chan event.SyncState, 32)
	e2eeCh := make(chan event.E2EESignal, 32)
	msgCh := make(chan string, 8)

	c.Handle.OnRawFrame(func(_ context.Context, ev event.RawFrame) { rawCh <- ev })
	c.Handle.OnControlEvent(func(_ context.Context, ev event.ControlEvent) { ctrlCh <- ev })
	c.Handle.OnSyncState(func(_ context.Context, ev event.SyncState) { syncCh <- ev })
	c.Handle.OnE2EESignal(func(_ context.Context, ev event.E2EESignal) { e2eeCh <- ev })
	c.Handle.OnMessage(func(context.Context, event.Message) { msgCh <- "Message" })
	c.Handle.OnGroupMessage(func(context.Context, event.GroupMessage) { msgCh <- "GroupMessage" })
	c.Handle.OnGroupControl(func(context.Context, event.GroupControl) { msgCh <- "GroupControl" })
	c.Handle.OnFriendControl(func(context.Context, event.FriendControl) { msgCh <- "FriendControl" })

	// 1) Control frames cmd 600..603: voice2text, translate (even with groupId / array), mute.
	ctrlFixtures := []struct {
		cmd     uint16
		actType string
		act     string
		body    string
	}{
		{601, "voice2text", "convert_finish", `{"controls":[{"content":{"act":"convert_finish","act_type":"voice2text","data":"{\"req_id\":\"v1\",\"text\":\"xin chao\",\"err\":0}"}}]}`},
		{601, "translate", "translate_incoming_resp", `{"controls":[{"content":{"act":"translate_incoming_resp","act_type":"translate","data":"{\"groupId\":\"42\",\"text\":\"hello\"}"}}]}`},
		{602, "translate", "update_setting", `{"controls":[{"content":{"act":"update_setting","act_type":"translate","data":"[{\"threadId\":\"42\"}]"}}]}`},
		{603, "mute", "set", `{"controls":[{"content":{"act":"set","act_type":"mute","data":{"toId":"123","duration":-1,"muteType":1}}}]}`},
	}
	for _, f := range ctrlFixtures {
		c.handleSocketFrame(ws.Frame{Cmd: f.cmd, SubCmd: 1}, []byte(f.body))
		select {
		case r := <-rawCh:
			if r.Cmd != f.cmd {
				t.Errorf("raw cmd=%d, want %d", r.Cmd, f.cmd)
			}
		case <-time.After(time.Second):
			t.Fatalf("missing RawFrame for %s", f.actType)
		}
		select {
		case ce := <-ctrlCh:
			if ce.Cmd != f.cmd || ce.ActType != f.actType || ce.Action != f.act || len(ce.Data) == 0 {
				t.Errorf("unexpected ControlEvent=%+v, want %s/%s", ce, f.actType, f.act)
			}
		case <-time.After(time.Second):
			t.Fatalf("missing ControlEvent for %s", f.actType)
		}
	}

	// 2) Transfer/backup control frames fire OnRawFrame + OnSyncState + OnControlEvent.
	for _, actType := range []string{"backup_pc2mb", "syncmsgmb", "transfer_msg", "transfer_sync2"} {
		body := fmt.Sprintf(`{"controls":[{"content":{"act":"notify","act_type":%q,"data":{"bkid":"bk1","uid":"9"}}}]}`, actType)
		c.handleSocketFrame(ws.Frame{Cmd: 601}, []byte(body))
		<-rawCh
		select {
		case ss := <-syncCh:
			if ss.Cmd != 601 || ss.ActType != actType || ss.Action != "notify" || len(ss.Data) == 0 {
				t.Errorf("unexpected SyncState=%+v", ss)
			}
		case <-time.After(time.Second):
			t.Fatalf("missing SyncState for %s", actType)
		}
		select {
		case ce := <-ctrlCh:
			if ce.ActType != actType {
				t.Errorf("ControlEvent actType=%q, want %q", ce.ActType, actType)
			}
		case <-time.After(time.Second):
			t.Fatalf("missing ControlEvent for %s", actType)
		}
	}

	// 3) Offline E2EE cmds 516..519 route to OnE2EESignal + OnRawFrame (never Message/GroupMessage).
	for _, cmd := range []uint16{516, 517, 518, 519} {
		c.handleSocketFrame(ws.Frame{Cmd: cmd}, []byte(`{"eesession":[{"cmd":561,"data":"enc"}]}`))
		<-rawCh
		select {
		case sig := <-e2eeCh:
			if sig.Cmd != cmd {
				t.Errorf("E2EESignal cmd=%d, want %d", sig.Cmd, cmd)
			}
		case <-time.After(time.Second):
			t.Fatalf("missing E2EESignal for cmd %d", cmd)
		}
	}

	// Ensure zero misrouted Message/GroupMessage/FriendControl/GroupControl events.
	done := make(chan struct{})
	c.Handle.OnConnected(func(context.Context, event.Connected) { close(done) })
	_ = c.Handle.Dispatch(context.Background(), event.Connected{})
	<-done
	select {
	case wrong := <-msgCh:
		t.Fatalf("misrouted event %q", wrong)
	default:
	}
}

func TestCoreGap9_ReactClearSendsNegativeOne(t *testing.T) {
	var innerMessages []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decrypt: %v", err)
			return
		}
		list := p["react_list"].([]any)
		entry := list[0].(map[string]any)
		var inner map[string]any
		if err := json.Unmarshal([]byte(entry["message"].(string)), &inner); err != nil {
			t.Errorf("unmarshal inner: %v", err)
			return
		}
		innerMessages = append(innerMessages, inner)
		fmt.Fprint(w, `{"error_code":0,"data":{}}`)
	}))
	defer server.Close()

	c := newServiceTestClient(t, server.URL)
	defer c.Close()

	if _, err := c.Message.React(t.Context(), ReactReq{ToUID: "100", MsgID: "m1", CliMsgID: "200", Icon: model.ReactClear}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Group.React(t.Context(), GroupReactReq{GroupID: "g100", MsgID: "m2", CliMsgID: "201", Icon: model.ReactClear}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Message.React(t.Context(), ReactReq{ToUID: "100", MsgID: "m3", CliMsgID: "202", Icon: model.ReactHaha}); err != nil {
		t.Fatal(err)
	}
	if innerMessages[0]["rType"] != float64(-1) || innerMessages[0]["rIcon"] != "" {
		t.Errorf("1-1 ReactClear=%#v, want rType=-1 rIcon=\"\"", innerMessages[0])
	}
	if innerMessages[1]["rType"] != float64(-1) || innerMessages[1]["rIcon"] != "" {
		t.Errorf("group ReactClear=%#v, want rType=-1 rIcon=\"\"", innerMessages[1])
	}
	if innerMessages[2]["rType"] != float64(0) || innerMessages[2]["rIcon"] != string(model.ReactHaha) {
		t.Errorf("ReactHaha=%#v, want rType=0", innerMessages[2])
	}
}

func TestCoreGapP101_LoginQROnScannedCallback(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/login/getServerInfo":
			fmt.Fprint(w, `{"error_code":0,"data":{"zpw_ver":694,"zpw_type":24,"zpw_ws":["wss://socket.example/ws"]}}`)
		case "/api/login/reqqr":
			writeEncryptedPreAuthJSON(t, w, r, map[string]any{
				"qr_cnt":         "qr-body",
				"chk_wait_scan":  server.URL + "/scan",
				"chk_wait_cfirm": server.URL + "/confirm",
				"qr_retry":       1,
				"qr_timeout":     2,
			})
		case "/scan":
			fmt.Fprint(w, `{"error_code":0,"data":{"avatar":"https://avatar.example/u1.jpg","display_name":"Minh Nguyen","uid":"4242"}}`)
		case "/confirm":
			fmt.Fprint(w, `{"error_code":0,"data":{"uid":"4242","dkey":"4242","zpw_sek":"sek-val"}}`)
		case "/api/login/getLoginInfo":
			writeEncryptedPreAuthJSON(t, w, r, map[string]any{
				"uid":     "4242",
				"zpw_enk": serviceTestSessionKey,
				"config":  map[string]any{"zpw_ws": []string{"wss://socket.example/ws"}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	c, err := NewClient(Config{
		SessionFile: filepath.Join(t.TempDir(), "session.json"),
		AuthDomain:  server.URL,
		HTTPClient:  server.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	var scanned QRScanInfo
	var order []string
	if err := c.Auth.LoginQR(t.Context(), LoginQROptions{
		OnState: func(s QRState) { order = append(order, "state:"+string(s)) },
		OnScanned: func(info QRScanInfo) {
			scanned = info
			order = append(order, "scanned")
		},
	}); err != nil {
		t.Fatalf("LoginQR: %v", err)
	}
	if scanned.Avatar != "https://avatar.example/u1.jpg" || scanned.DisplayName != "Minh Nguyen" || scanned.UID != "4242" || len(scanned.Raw) == 0 {
		t.Fatalf("unexpected QRScanInfo: %+v", scanned)
	}
	wantOrder := []string{"state:requesting", "state:waiting_scan", "scanned", "state:waiting_confirm", "state:authenticated"}
	if !reflect.DeepEqual(order, wantOrder) {
		t.Fatalf("callback order=%v, want %v", order, wantOrder)
	}
}

func TestCoreGapP102_APIErrorUnwrapSessionExpired(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  *APIError
		want error
	}{
		{"code 600", &APIError{ErrorCode: CodeSessionExpired}, ErrSessionExpired},
		{"code 604", &APIError{ErrorCode: CodeSessionInvalid}, ErrSessionExpired},
		{"code 3000", &APIError{ErrorCode: CodeMaxConnections}, ErrSessionExpired},
		{"getLoginInfo rejection", &APIError{ServiceCode: 11134, ErrorCode: -123}, ErrSessionExpired},
		{"getLoginInfo rate limit stays rate limited", &APIError{ServiceCode: 11134, ErrorCode: CodeRateLimitExceeded}, ErrRateLimited},
		{"qr expired", &APIError{ErrorCode: CodeQRExpired}, ErrQRExpired},
		{"qr rejected", &APIError{ErrorCode: CodeQRUserRejected}, ErrQRRejected},
		{"group locked", &APIError{ErrorCode: CodeGroupLocked}, ErrGroupChatLocked},
		{"blocked", &APIError{ErrorCode: CodeBlockedByUser}, ErrBlockedByUser},
		{"stranger link", &APIError{ErrorCode: CodeStrangerLink}, ErrStrangerLinkForbidden},
		{"decrypt fail", &APIError{ErrorCode: CodeDecryptFailed}, ErrInvalidEncryption},
		{"retry later", &APIError{ErrorCode: CodeRetryLater}, ErrRateLimited},
		{"unrelated error", &APIError{ServiceCode: 11151, ErrorCode: -99}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.want == nil {
				if got := tc.err.Unwrap(); got != nil {
					t.Fatalf("Unwrap()=%v, want nil", got)
				}
				return
			}
			if !errors.Is(tc.err, tc.want) {
				t.Fatalf("errors.Is(%+v, %v) = false (Unwrap=%v)", tc.err, tc.want, tc.err.Unwrap())
			}
		})
	}
}

func TestCoreGapP103_AliasListV2Page(t *testing.T) {
	var payloads []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/alias/list/v2" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		p, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decrypt: %v", err)
			return
		}
		payloads = append(payloads, p)
		fmt.Fprint(w, `{"error_code":0,"data":{"items":[]}}`)
	}))
	defer server.Close()

	c := newServiceTestClient(t, server.URL)
	defer c.Close()

	if _, err := c.Alias.ListV2Page(t.Context(), 2, 50); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Alias.ListV2(t.Context()); err != nil {
		t.Fatal(err)
	}
	if payloads[0]["page"] != float64(2) || payloads[0]["count"] != float64(50) || payloads[0]["src"] != float64(-1) {
		t.Errorf("ListV2Page payload=%#v", payloads[0])
	}
	if payloads[1]["page"] != float64(1) || payloads[1]["count"] != float64(100) || payloads[1]["src"] != float64(-1) {
		t.Errorf("ListV2 payload=%#v", payloads[1])
	}
}

func TestCoreGapP104_PinNonTextMessages(t *testing.T) {
	var payloads []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decrypt: %v", err)
			return
		}
		payloads = append(payloads, p)
		fmt.Fprint(w, `{"error_code":0,"data":{"id":"topic1"}}`)
	}))
	defer server.Close()

	c := newServiceTestClient(t, server.URL)
	defer c.Close()
	c.session.SelfID = "42"

	// Photo pin in group -> PC msg_type=32 + thumb.
	photoMsg := model.Message{
		MsgID: "m10", CliMsgID: "c10", UIDFrom: "0", SenderName: "Me", MsgType: model.MsgTypePhoto, Content: "Beach",
		Attachment: &model.Attachment{Thumb: "https://img.example/t.jpg"},
	}
	if _, err := c.Board.PinMessage(t.Context(), "g99", photoMsg); err != nil {
		t.Fatalf("PinMessage photo: %v", err)
	}
	var p0 map[string]any
	if err := json.Unmarshal([]byte(payloads[0]["params"].(string)), &p0); err != nil {
		t.Fatal(err)
	}
	if payloads[0]["type"] != float64(2) || p0["msg_type"] != float64(32) || p0["thumb"] != "https://img.example/t.jpg" || p0["senderUid"] != "42" {
		t.Errorf("group photo pin=%#v params=%#v", payloads[0], p0)
	}

	// Link pin in 1-1 friend board -> PC msg_type=40 + href + thumb.
	linkMsg := model.Message{
		MsgID: "m11", CliMsgID: "c11", UIDFrom: "88", SenderName: "An", MsgType: model.MsgTypeLink,
		Link: &model.LinkCard{URL: "https://zalo.me", Title: "Zalo", ThumbURL: "https://zalo.me/t.png"},
	}
	if _, err := c.Board.PinDirectMessage(t.Context(), "88", linkMsg, 5); err != nil {
		t.Fatalf("PinDirectMessage link: %v", err)
	}
	topic := payloads[1]["topic"].(map[string]any)
	var p1 map[string]any
	if err := json.Unmarshal([]byte(topic["params"].(string)), &p1); err != nil {
		t.Fatal(err)
	}
	if p1["msg_type"] != float64(40) || p1["href"] != "https://zalo.me" || p1["thumb"] != "https://zalo.me/t.png" || p1["title"] != "Zalo" {
		t.Errorf("direct link pin params=%#v", p1)
	}

	// File pin in group -> PC msg_type=46 + extra.
	fileMsg := model.Message{
		MsgID: "m12", CliMsgID: "c12", UIDFrom: "88", MsgType: model.MsgTypeFile,
		Attachment: &model.Attachment{Title: "spec.pdf", Params: `{"fileSize":1024}`},
	}
	if _, err := c.Board.PinMessage(t.Context(), "g99", fileMsg); err != nil {
		t.Fatalf("PinMessage file: %v", err)
	}
	var p2 map[string]any
	_ = json.Unmarshal([]byte(payloads[2]["params"].(string)), &p2)
	if p2["msg_type"] != float64(46) || p2["title"] != "spec.pdf" || p2["extra"] != `{"fileSize":1024}` {
		t.Errorf("group file pin params=%#v", p2)
	}

	// Poll pin -> topic type 3 (POLL_TOPIC).
	pollMsg := model.Message{
		MsgID: "m13", CliMsgID: "c13", UIDFrom: "88", MsgType: model.MsgType("chat.poll"),
		RawContent: json.RawMessage(`{"poll_id":500,"question":"Vote now"}`),
	}
	if _, err := c.Board.PinMessage(t.Context(), "g99", pollMsg); err != nil {
		t.Fatalf("PinMessage poll: %v", err)
	}
	var p3 map[string]any
	_ = json.Unmarshal([]byte(payloads[3]["params"].(string)), &p3)
	if payloads[3]["type"] != float64(3) || p3["pollId"] != float64(500) || p3["title"] != "Vote now" {
		t.Errorf("group poll pin=%#v params=%#v", payloads[3], p3)
	}

	// Recalled message rejected; PinTextMessage still rejects non-text (compat).
	if _, err := c.Board.PinMessage(t.Context(), "g99", model.Message{MsgID: "m14", CliMsgID: "c14", UIDFrom: "88", MsgType: model.MsgTypeUndo}); err == nil {
		t.Fatal("expected recalled message to be rejected")
	}
	if _, err := c.Board.PinTextMessage(t.Context(), "g99", photoMsg); err == nil {
		t.Fatal("expected PinTextMessage to continue rejecting non-text")
	}
}

func TestCoreGapP106_ConvUpdatePinnedInTab(t *testing.T) {
	var paths []string
	var payloads []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		p, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decrypt: %v", err)
			return
		}
		payloads = append(payloads, p)
		fmt.Fprint(w, `{"error_code":0,"data":{}}`)
	}))
	defer server.Close()

	c := newServiceTestClient(t, server.URL)
	defer c.Close()

	if _, err := c.Conv.UpdatePinned(t.Context(), 7, []string{"g1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Conv.UpdatePinnedV2(t.Context(), []string{"g1"}, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Conv.UpdatePinnedInTab(t.Context(), []string{"u9"}, 1, 1); err != nil {
		t.Fatal(err)
	}

	if paths[0] != "POST /api/pinconvers/update" || payloads[0]["version"] != float64(7) {
		t.Errorf("UpdatePinned: path=%s payload=%#v", paths[0], payloads[0])
	}
	if paths[1] != "POST /api/pinconvers/updatev2" || payloads[1]["actionType"] != float64(1) || payloads[1]["tab"] != float64(0) {
		t.Errorf("UpdatePinnedV2: path=%s payload=%#v", paths[1], payloads[1])
	}
	if paths[2] != "POST /api/pinconvers/updatev2" || payloads[2]["actionType"] != float64(1) || payloads[2]["tab"] != float64(1) {
		t.Errorf("UpdatePinnedInTab(Khac): path=%s payload=%#v", paths[2], payloads[2])
	}
}

func TestCoreGapP110_MediaStorePCWireParams(t *testing.T) {
	var routes []string
	var payloads []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		routes = append(routes, r.Method+" "+r.URL.Path)
		p, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decrypt: %v", err)
			return
		}
		payloads = append(payloads, p)
		fmt.Fprint(w, `{"error_code":0,"data":{"items":[]}}`)
	}))
	defer server.Close()

	c := newServiceTestClient(t, server.URL)
	defer c.Close()
	c.session.SelfID = "100"
	c.session.Send2MeID = "999999"

	if _, err := c.File.ListMediaStore(t.Context(), MediaStoreListReq{
		TargetID: "g42", IsGroup: true, Type: 2, Limit: 50, LastMsgID: "888", LastFetchID: 777,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.File.ListOneOneMedia(t.Context(), MediaStoreListReq{
		TargetID: "999999", Type: 1, Limit: 25, LastMsgID: "666", LastFetchID: 555,
	}); err != nil {
		t.Fatal(err)
	}
	// PC sendToMeId-only routing helper:
	if _, err := c.File.ListConversationMedia(t.Context(), MediaStoreListReq{TargetID: "999999", Type: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.File.ListConversationMedia(t.Context(), MediaStoreListReq{TargetID: "200", Type: 1}); err != nil {
		t.Fatal(err)
	}

	p0 := payloads[0]
	if routes[0] != "GET /api/mediastore/list" ||
		p0["media_type"] != "file" || p0["limit"] != float64(50) ||
		p0["last_id"] != "888" || p0["lastFetchId"] != float64(777) ||
		p0["group_id"] != "42" || p0["imei"] == nil {
		t.Fatalf("ListMediaStore payload=%#v", p0)
	}
	for _, legacy := range []string{"type", "lastMsgId", "toid", "grid"} {
		if _, exists := p0[legacy]; exists {
			t.Errorf("ListMediaStore still sent legacy key %q: %#v", legacy, p0)
		}
	}

	p1 := payloads[1]
	if routes[1] != "GET /api/media/oneone/list" ||
		p1["media_type"] != "media" || p1["limit"] != float64(25) ||
		p1["last_id"] != "666" || p1["lastFetchId"] != float64(555) {
		t.Fatalf("ListOneOneMedia payload=%#v", p1)
	}
	for _, unexpected := range []string{"group_id", "toid", "imei", "type", "lastMsgId"} {
		if _, exists := p1[unexpected]; exists {
			t.Errorf("ListOneOneMedia sent unexpected key %q: %#v", unexpected, p1)
		}
	}

	if routes[2] != "GET /api/media/oneone/list" || routes[3] != "GET /api/mediastore/list" {
		t.Fatalf("ListConversationMedia routing=%v, want oneone for sendToMeId and mediastore for regular peer", routes[2:4])
	}
}

func TestCoreGapP108_CloudBackupPC2MobileFormDataAndHost(t *testing.T) {
	// Verify default fallback domain matches Zalo PC bkpc2mb.zaloapp.com and normalizes aliases.
	reg := endpoints.NewRegistry()
	if got := reg.Resolve(endpoints.DomainBackupPCMobile); got != "https://bkpc2mb.zaloapp.com" {
		t.Fatalf("default backup domain = %q, want https://bkpc2mb.zaloapp.com", got)
	}
	reg.IngestServerConfig(map[string]any{
		"zpw_service_map_new": map[string]any{"backup_pc_mobile": "https://bk-override.example/"},
	})
	if got := reg.Resolve(endpoints.DomainBackupPCMobile); got != "https://bk-override.example" {
		t.Fatalf("normalized backup_pc_mobile = %q", got)
	}

	var respBody string
	var gotRetryHeader string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/message/get_backupmsginfo":
			gotRetryHeader = r.Header.Get("nretry")
			fmt.Fprint(w, `{"error_code":0,"data":{"ok":true}}`)
			return
		case "/api/backuppc2mb/upload":
			if r.Method != http.MethodPost {
				t.Errorf("method=%s, want POST", r.Method)
			}
			if r.URL.Query().Has("params") || r.URL.Query().Has("param") {
				t.Errorf("backup upload must not put params in URL query: %s", r.URL.RawQuery)
			}
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Errorf("parse multipart: %v", err)
				return
			}
			encParam := r.FormValue("param")
			if encParam == "" {
				t.Errorf("missing multipart field param")
				return
			}
			plain, err := crypto.DecryptSessionString(encParam, serviceTestSessionKey)
			if err != nil {
				t.Errorf("decrypt param: %v", err)
				return
			}
			var decoded map[string]any
			if err := json.Unmarshal(plain, &decoded); err != nil {
				t.Errorf("unmarshal param: %v", err)
				return
			}
			if decoded["bkid"] != "bk-123" {
				t.Errorf("bkid=%v", decoded["bkid"])
			}
			batchStr, ok := decoded["batch_data"].(string)
			if !ok {
				t.Errorf("batch_data should be JSON string, got %T (%v)", decoded["batch_data"], decoded["batch_data"])
			} else {
				checkWireJSON(t, []byte(batchStr), `{"last":0,"chunk_id":1,"total_chunk":2,"size":1024}`)
			}
			file, header, err := r.FormFile("file_data")
			if err != nil {
				t.Errorf("missing file_data part: %v", err)
				return
			}
			defer file.Close()
			if header.Filename != "backup_chunk" {
				t.Errorf("filename=%q, want backup_chunk", header.Filename)
			}
			content, _ := io.ReadAll(file)
			if !bytes.Equal(content, []byte("chunk-bytes")) {
				t.Errorf("file_data content=%q", content)
			}
			fmt.Fprint(w, respBody)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	c := newServiceTestClient(t, server.URL)
	defer c.Close()

	input := map[string]any{
		"bkid":       "bk-123",
		"batch_data": map[string]any{"last": 0, "chunk_id": 1, "total_chunk": 2, "size": 1024},
	}
	respBody = `{"error_code":0,"data":{"uploaded":true}}`
	if _, err := c.Cloud.UploadBackupPC2Mobile(t.Context(), input, "", []byte("chunk-bytes")); err != nil {
		t.Fatalf("UploadBackupPC2Mobile success: %v", err)
	}
	if _, ok := input["batch_data"].(map[string]any); !ok {
		t.Fatal("UploadBackupPC2Mobile mutated caller input map")
	}

	// Retryable code 220 must surface as APIError (not silently acked like media chunk upload).
	encrypted220, err := crypto.EncryptSessionString(`{"error_code":220,"error_message":"busy","data":{}}`, serviceTestSessionKey)
	if err != nil {
		t.Fatal(err)
	}
	respBody = fmt.Sprintf(`{"error_code":0,"data":%q}`, encrypted220)
	_, err = c.Cloud.UploadBackupPC2Mobile(t.Context(), input, "", []byte("chunk-bytes"))
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.ServiceCode != 13538 || apiErr.ErrorCode != 220 {
		t.Fatalf("expected APIError 220 from backup upload, got %v", err)
	}

	// GetBackupMsgInfoRetry passes explicit nretry header.
	if _, err := c.Cloud.GetBackupMsgInfoRetry(t.Context(), 3); err != nil {
		t.Fatalf("GetBackupMsgInfoRetry: %v", err)
	}
	if gotRetryHeader != "3" {
		t.Fatalf("nretry=%q, want 3", gotRetryHeader)
	}

	// RequestSyncCommand validates allowed WS cmds (590..592, 630..634).
	if _, err := c.Cloud.RequestSyncCommand(t.Context(), 999, nil); err == nil {
		t.Fatal("expected unsupported WS command 999 to fail")
	}
	if _, err := c.Cloud.RequestSyncCommand(t.Context(), 631, map[string]any{}); !errors.Is(err, ErrSocketClosed) {
		t.Fatalf("expected ErrSocketClosed for cmd 631 without live WS, got %v", err)
	}
}

func TestLiveSchema_ProfileGetMeUnwrapsProfileObject(t *testing.T) {
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, body)
	}))
	defer server.Close()

	c := newServiceTestClient(t, server.URL)
	defer c.Close()

	// Real /api/social/profile/me-v2 wraps fields inside {"profile": {...}}.
	body = `{"error_code":0,"data":{"profile":{"userId":"123456","displayName":"Test User","zaloName":"Test Zalo","avatar":"https://s160-ava-talk.zadn.vn/test.jpg","gender":1}}}`
	info, err := c.Profile.GetMe(t.Context())
	if err != nil {
		t.Fatalf("GetMe wrapped: %v", err)
	}
	if info.UID != "123456" || info.DisplayName != "Test User" || info.ZaloName != "Test Zalo" || info.Avatar != "https://s160-ava-talk.zadn.vn/test.jpg" {
		t.Fatalf("unexpected wrapped AccountInfo: %+v", info)
	}
	if !bytes.Contains(info.Raw, []byte(`"profile"`)) {
		t.Fatalf("expected Raw to retain full envelope data, got %s", info.Raw)
	}

	// Legacy flat payload continues to decode cleanly.
	body = `{"error_code":0,"data":{"userId":"654321","displayName":"Flat User","avatar":"https://s160-ava-talk.zadn.vn/flat.jpg"}}`
	flat, err := c.Profile.GetMe(t.Context())
	if err != nil {
		t.Fatalf("GetMe flat: %v", err)
	}
	if flat.UID != "654321" || flat.DisplayName != "Flat User" {
		t.Fatalf("unexpected flat AccountInfo: %+v", flat)
	}
}

func TestLiveSchema_ListActiveDevicesSupportsCompanionsObject(t *testing.T) {
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, body)
	}))
	defer server.Close()

	c := newServiceTestClient(t, server.URL)
	defer c.Close()
	c.registry.RestoreServiceMap(nil, map[string]string{endpoints.DomainAuthExtra: server.URL})
	body = `{"error_code":0,"data":{"devices":{"masterId":"99","lastUpdateTs":1700000123,"companions":[{"id":"comp-1","linkId":"lnk-9","platform":2,"status":1,"expireTs":1700099999}]}}}`
	devs, err := c.Auth.ListActiveDevices(t.Context())
	if err != nil {
		t.Fatalf("ListActiveDevices companions object: %v", err)
	}
	if len(devs) != 1 || devs[0].DeviceName != "comp-1" || devs[0].Platform != "2" || devs[0].SessionInfo != "lnk-9" || devs[0].LoginTime != 1700099999 {
		t.Fatalf("unexpected companion devices: %+v", devs)
	}

	// Empty companions object returns empty slice without error.
	body = `{"error_code":0,"data":{"devices":{"masterId":"99","lastUpdateTs":1700000123,"companions":[]}}}`
	empty, err := c.Auth.ListActiveDevices(t.Context())
	if err != nil {
		t.Fatalf("ListActiveDevices empty companions: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("expected 0 devices, got %d", len(empty))
	}

	// Legacy array wrapper still works.
	body = `{"error_code":0,"data":{"devices":[{"deviceName":"Desktop","platform":"win32","loginTime":1700000000}]}}`
	legacy, err := c.Auth.ListActiveDevices(t.Context())
	if err != nil {
		t.Fatalf("ListActiveDevices legacy array: %v", err)
	}
	if len(legacy) != 1 || legacy[0].DeviceName != "Desktop" || legacy[0].Platform != "win32" {
		t.Fatalf("unexpected legacy devices: %+v", legacy)
	}
}

func TestLiveSchema_WSClearUnreadsParsesIDToAndNumericIsGroup(t *testing.T) {
	c, err := NewClient(Config{HandlerWorkers: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	var got []event.ClearUnread
	done := make(chan struct{}, 3)
	off := c.Handle.OnClearUnread(func(_ context.Context, ev event.ClearUnread) {
		got = append(got, ev)
		done <- struct{}{}
	})
	defer off()

	// Real Zalo WS clearUnreads uses idTo + numeric isGroup (0/1) + lastMsgId.
	payload := []byte(`{"clearUnreads":[
		{"actionId":"","idTo":"900719925474099301","isGroup":1,"lastMsgId":"1700000000001","type":1},
		{"actionId":"","idTo":"900719925474099302","isGroup":0,"lastMsgId":"1700000000002","type":0},
		{"convId":"g99","isGroup":true}
	]}`)
	c.handlePushPayload(ws.CmdPushOneOne, payload)
	for range 3 {
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for ClearUnread events, got %d: %+v", len(got), got)
		}
	}
	if got[0].ConvID != "900719925474099301" || !got[0].IsGroup {
		t.Fatalf("clearUnreads[0] mismatch: %+v", got[0])
	}
	if got[1].ConvID != "900719925474099302" || got[1].IsGroup {
		t.Fatalf("clearUnreads[1] mismatch: %+v", got[1])
	}
	if got[2].ConvID != "g99" || !got[2].IsGroup {
		t.Fatalf("clearUnreads[2] mismatch: %+v", got[2])
	}
}
