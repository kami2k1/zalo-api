package zalo

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDeleteConversationWithIDsPreservesWatermarkFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		payload, err := encryptedPayloadFromRequest(r)
		if err != nil {
			t.Errorf("decode %s: %v", r.URL.Path, err)
			fmt.Fprint(w, `{"error_code":1}`)
			return
		}
		if r.URL.Path == "/api/message/deleteconver" {
			if payload["cliMsgId"] != "client-1" {
				t.Errorf("direct cliMsgId=%v", payload["cliMsgId"])
			}
			var conv map[string]any
			if err := json.Unmarshal([]byte(payload["conver"].(string)), &conv); err != nil || conv["globalMsgId"] != "global-1" {
				t.Errorf("direct conver=%v err=%v", payload["conver"], err)
			}
		} else if r.URL.Path == "/api/group/deleteconver" {
			if payload["cliMsgId"] != "client-2" || payload["grid"] != "23" {
				t.Errorf("group payload=%v", payload)
			}
			var conv map[string]any
			if err := json.Unmarshal([]byte(payload["conver"].(string)), &conv); err != nil || conv["globalMsgId"] != "global-2" {
				t.Errorf("group conver=%v err=%v", payload["conver"], err)
			}
		} else {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		fmt.Fprint(w, `{"error_code":0,"data":{}}`)
	}))
	defer server.Close()
	c := newServiceTestClient(t, server.URL)
	defer c.Close()
	if _, err := c.Message.DeleteConversationWithIDs(t.Context(), "77", "client-1", "global-1", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Group.DeleteConversationWithIDs(t.Context(), "g23", "client-2", "global-2", 1); err != nil {
		t.Fatal(err)
	}
}
