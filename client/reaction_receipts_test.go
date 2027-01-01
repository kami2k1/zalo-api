package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"sync"
	"testing"

	"github.com/kami2k1/zalo-api/model"
)

func TestReactionReceiptWireShapes(t *testing.T) {
	type observed struct {
		method, path string
		body         map[string]any
	}
	calls := make(chan observed, 12)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Error(err)
		}
		calls <- observed{r.Method, r.URL.Path, p}
		fmt.Fprint(w, `{"error_code":0,"data":{"clearUnreadInfo":[]}}`)
	}))
	defer server.Close()
	c := newServiceTestClient(t, server.URL)
	defer c.Close()
	ctx := t.Context()
	imei := identityIMEI(c)
	const rid = "9999999999999999991"
	ids := []any{rid}
	check := func(err error, method, path string, want map[string]any) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		got := <-calls
		if got.method != method || got.path != path || !reflect.DeepEqual(got.body, want) {
			t.Fatalf("%s %s %+v, expected %s %s %+v", got.method, got.path, got.body, method, path, want)
		}
	}
	dm := ReactReceiptReq{SenderID: "42", ReactInfos: []uint64{9999999999999999991}}
	gr := GroupReactReceiptReq{GroupID: "g7", ReactInfos: []model.ID{rid}}
	_, err := c.Message.ReactDelivered(ctx, dm)
	check(err, "POST", "/api/message/react_delivered", map[string]any{"msg_ids": ids, "imei": imei})
	_, err = c.Group.ReactDelivered(ctx, gr)
	check(err, "POST", "/api/group/react_delivered", map[string]any{"grid": "7", "msg_ids": ids, "imei": imei})
	_, err = c.Message.ReactSeen(ctx, dm)
	check(err, "POST", "/api/message/react_seen", map[string]any{"seenInfos": []any{map[string]any{"uid": "42", "msgIds": ids}}, "imei": imei})
	_, err = c.Group.ReactSeen(ctx, gr)
	check(err, "POST", "/api/group/react_seen", map[string]any{"seenInfos": []any{map[string]any{"groupId": "7", "msgIds": ids}}, "imei": imei})
	_, err = c.Message.GetLastSeenReact(ctx, LastSeenReactReq{GroupIDs: []model.ID{"g7"}, UserIDs: []model.ID{"42"}})
	check(err, "GET", "/api/react/gLastSn", map[string]any{"group": []any{"7"}, "oneone": []any{"42"}})
	_, err = c.Message.GetLastSeenReact(ctx, LastSeenReactReq{ReactInfos: []string{"42"}})
	check(err, "GET", "/api/react/gLastSn", map[string]any{"group": []any{}, "oneone": []any{"42"}})
	for _, bad := range []any{nil, []string{"0"}, []string{""}, []string{"g42"}, []any{map[string]any{"msgId": "13"}}} {
		if _, err = c.Message.ReactSeen(ctx, ReactReceiptReq{SenderID: "42", ReactInfos: bad}); err == nil {
			t.Fatalf("accepted invalid reaction IDs %v", bad)
		}
	}
	if len(calls) != 0 {
		t.Fatal("unexpected network request")
	}
}

func TestGroupGetStatusSendsOnlyMemberIDs(t *testing.T) {
	var mu sync.Mutex
	var requests [][]string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/group/getgi/v2":
			var ids = []string{"0", "100", "101"}
			for i := 101; i <= 205; i++ {
				ids = append(ids, strconv.Itoa(i))
			}
			a, _ := json.Marshal(ids)
			fmt.Fprintf(w, `{"error_code":0,"data":{"groupId":"23","memberIds":%s}}`, a)
		case "/api/group/getStatusMsg":
			p, err := encryptedPayloadFromRequest(r)
			if err != nil {
				t.Error(err)
			}
			var query struct {
				Data []struct {
					TID string   `json:"tId"`
					IDs []string `json:"ids"`
				} `json:"data"`
			}
			if err = json.Unmarshal([]byte(fmt.Sprint(p["param"])), &query); err != nil || len(query.Data) != 1 || query.Data[0].TID != "23" {
				t.Error("wrong group status request")
				http.Error(w, "bad request", 400)
				return
			}
			mu.Lock()
			requests = append(requests, query.Data[0].IDs)
			mu.Unlock()
			fmt.Fprint(w, `{"error_code":0,"data":{"statusInfos":[{"tId":"23","ids":[]}]}}`)
		default:
			t.Errorf("unexpected %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	c := newServiceTestClient(t, server.URL)
	defer c.Close()
	c.session.SelfID = "100"
	got, err := c.Group.GetStatus(t.Context(), "g23", "9007199254740999", "unrelated")
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(requests) != 2 || len(requests[0]) != 100 || len(requests[1]) != 5 {
		t.Fatalf("invalid batching %v", requests)
	}
	for i, id := range append(requests[0], requests[1]...) {
		if id != strconv.Itoa(101+i) {
			t.Fatalf("unexpected member ID %s", id)
		}
	}
	var reply struct {
		StatusInfos []json.RawMessage `json:"statusInfos"`
	}
	if got.MsgID != "9007199254740999" || json.Unmarshal(got.Raw, &reply) != nil || len(reply.StatusInfos) != 2 {
		t.Fatal("missing original ID or merged cursors")
	}
}
