package client

import (
	"fmt"
	"github.com/kami2k1/zalo-api/model"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"testing"
)

func TestDeleteConversationAtContract(t *testing.T) {
	type received struct {
		path, method string
		p            map[string]any
	}
	got := make(chan received, 12)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Error(err)
		}
		got <- received{r.URL.Path, r.Method, p}
		fmt.Fprint(w, `{"error_code":0,"data":{}}`)
	}))
	defer server.Close()
	c := newServiceTestClient(t, server.URL)
	defer c.Close()
	c.session.SelfID = "100"
	ids := map[string]bool{"2001": true}
	for _, tc := range []struct {
		path             string
		group, encrypted bool
		owner, expected  model.ID
	}{
		{"/api/message/deleteconver", false, false, "77", "77"},
		{"/api/group/deleteconver", true, false, "88", "88"},
		{"/api/e2ee/pc/message/deleteconver", false, true, "0", "100"},
		{"/api/e2ee/pc/group/deleteConv", true, true, "88", "88"},
		{"/api/message/deleteconver", false, false, "77", "77"},
	} {
		last := ConversationWatermark{OwnerID: tc.owner, CliMsgID: "2001", GlobalMsgID: "9999999999999999991"}
		var err error
		if tc.group {
			_, err = c.Group.DeleteConversationAt(t.Context(), "g23", last, tc.encrypted)
		} else {
			_, err = c.Message.DeleteConversationAt(t.Context(), "77", last, tc.encrypted)
		}
		if err != nil {
			t.Fatal(err)
		}
		r := <-got
		if r.path != tc.path || r.method != "POST" {
			t.Fatalf("wrong route %+v", r)
		}
		op, _ := r.p["cliMsgId"].(string)
		if _, err := strconv.ParseUint(op, 10, 64); err != nil || ids[op] {
			t.Fatalf("reused or invalid operation ID %q", op)
		}
		ids[op] = true
		imei, _, _, _ := c.http.Identity()
		want := map[string]any{"cliMsgId": op, "imei": imei, "onlyMe": float64(1), "conver": map[string]any{"ownerId": tc.expected.String(), "cliMsgId": "2001", "globalMsgId": "9999999999999999991"}}
		if tc.group {
			want["grid"] = "23"
		} else {
			want["toid"] = "77"
			if tc.encrypted {
				want["destType"] = float64(3)
			}
		}
		if !reflect.DeepEqual(r.p, want) {
			t.Errorf("%s payload=%#v want %#v", r.path, r.p, want)
		}
	}
	if _, err := c.Message.DeleteConversationAt(t.Context(), "77", ConversationWatermark{GlobalMsgID: "1"}, false); err == nil || len(got) != 0 {
		t.Fatal("sent incomplete deletion request")
	}
}

func TestDeleteMessageRoutesKeepRequestIDSeparate(t *testing.T) {
	type request struct {
		path string
		body map[string]any
	}
	got := make(chan request, 5)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Error(err)
		}
		got <- request{r.URL.Path, p}
		fmt.Fprint(w, `{"error_code":0,"data":{}}`)
	}))
	defer server.Close()
	c := newServiceTestClient(t, server.URL)
	defer c.Close()
	c.session.SelfID = "100"
	for _, tc := range []struct {
		path             string
		group, encrypted bool
	}{
		{"/api/message/delete", false, false}, {"/api/group/deletemsg", true, false},
		{"/api/e2ee/pc/message/delete", false, true}, {"/api/e2ee/pc/group/deleteMsg", true, true},
	} {
		var err error
		if tc.group {
			_, err = c.Group.DeleteMsg(t.Context(), GroupDeleteMsgReq{GroupID: "g23", OwnerID: "72", MsgID: "88", CliMsgID: "221", OnlyMe: 1, Encrypted: tc.encrypted})
		} else {
			_, err = c.Message.Delete(t.Context(), DeleteMsgReq{ToUID: "72", OwnerID: "72", MsgID: "88", CliMsgID: "221", OnlyMe: 1, Encrypted: tc.encrypted})
		}
		if err != nil {
			t.Fatal(err)
		}
		r := <-got
		p := r.body
		op, _ := p["cliMsgId"].(string)
		if r.path != tc.path || op == "" || op == "221" || p["onlyMe"] != float64(1) {
			t.Fatalf("wrong request %+v", r)
		}
		dest := "100"
		if tc.group {
			dest = "23"
			if p["grid"] != "23" || p["imei"] != nil || p["destType"] != nil {
				t.Fatalf("wrong group fields %#v", p)
			}
		} else if p["toid"] != "72" || (p["destType"] == float64(3)) != tc.encrypted {
			t.Fatalf("wrong direct fields %#v", p)
		}
		want := []any{map[string]any{"ownerId": "72", "globalMsgId": "88", "cliMsgId": "221", "destId": dest}}
		if !reflect.DeepEqual(p["msgs"], want) {
			t.Fatalf("%s items %#v", tc.path, p["msgs"])
		}
	}
}
