package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestQuickMessageDesktopMutations(t *testing.T) {
	media := map[string]any{"items": []any{map[string]any{
		"type": 0, "photoId": 701, "rawUrl": "https://photo.zadn.vn/example.jpg",
	}}}
	for _, tc := range []struct {
		name string
		req  QuickMsgReq
		want string
		ack  string
	}{
		{"create", QuickMsgReq{Keyword: "gia", Title: "  Bảng giá  ", Type: 1, Media: media},
			`{"keyword":"gia","message":{"title":"Bảng giá","params":""},"type":1,"media":{"items":[{"type":0,"photoId":701,"rawUrl":"https://photo.zadn.vn/example.jpg"}]}}`,
			`{"version":4,"item":{"id":81,"keyword":"gia","message":{"title":"Bảng giá","params":""}}}`},
		{"update", QuickMsgReq{ItemID: 81, Keyword: "gia", Title: "Đã sửa"},
			`{"itemId":81,"keyword":"gia","message":{"title":"Đã sửa","params":""},"type":0,"media":null}`,
			`{"version":5,"item":{"id":81,"keyword":"gia","message":{"title":"Đã sửa","params":""}}}`},
		{"delete", QuickMsgReq{ItemID: 81}, `{"itemIds":[81]}`, `{"version":6,"itemIds":[81]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var want map[string]any
			if err := json.Unmarshal([]byte(tc.want), &want); err != nil {
				t.Fatal(err)
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/api/quickmessage/"+tc.name {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				got, err := encryptedPayloadFromRequest(r)
				if err != nil {
					t.Error(err)
					return
				}
				if tc.name == "create" {
					if _, ok := got["imei"].(string); !ok {
						t.Error("missing device identifier on create")
					}
					delete(got, "imei")
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("desktop payload mismatch: got %v, want %v", got, want)
				}
				_, _ = w.Write([]byte(`{"error_code":0,"data":` + tc.ack + `}`))
			}))
			defer server.Close()
			c := newServiceTestClient(t, server.URL)
			defer c.Close()
			var raw json.RawMessage
			var err error
			ctx := context.Background()
			switch tc.name {
			case "create":
				raw, err = c.QuickMsg.Create(ctx, tc.req)
			case "update":
				raw, err = c.QuickMsg.Update(ctx, tc.req)
			case "delete":
				raw, err = c.QuickMsg.Delete(ctx, []int{tc.req.ItemID})
			}
			if err != nil || string(raw) != tc.ack {
				t.Fatalf("unexpected receipt: %s, %v", raw, err)
			}
		})
	}
}
