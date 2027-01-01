package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kami2k1/zalo-api/internal/crypto"
)

func TestPCUnreadMarkRequests(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := crypto.DecryptSessionString(r.FormValue("params"), serviceTestSessionKey)
		if err != nil {
			t.Error(err)
			return
		}
		if r.URL.Path == "/api/conv/getUnreadMark" && r.Method == "GET" {
			checkWireJSON(t, raw, "{}")
		} else {
			var env struct{ Param string }
			if r.Method != "POST" || json.Unmarshal(raw, &env) != nil {
				t.Error("bad envelope")
				return
			}
			var expected string
			var value struct{ ConvsGroup, ConvsGroupData []struct{ TS int64 } }
			switch r.URL.Path {
			case "/api/conv/addUnreadMark":
				expected = `{"imei":"fixture","convsGroup":[{"id":"12","cliMsgId":"-1","fromUid":"-1","ts":TIME}],"convsUser":[{"id":"45","cliMsgId":"-1","fromUid":"-1","ts":TIME}]}`
				if json.Unmarshal([]byte(env.Param), &value) != nil {
					t.Error("bad add format")
					return
				}
			case "/api/conv/removeUnreadMark":
				expected = `{"convsGroup":["12"],"convsUser":["45"],"convsGroupData":[{"id":"12","ts":TIME}],"convsUserData":[{"id":"45","ts":TIME}]}`
				var out struct{ ConvsGroupData []struct{ TS int64 } }
				if json.Unmarshal([]byte(env.Param), &out) != nil {
					t.Error("bad remove format")
					return
				}
				value.ConvsGroup = out.ConvsGroupData
			default:
				t.Error("unexpected path")
				return
			}
			if len(value.ConvsGroup) != 1 || value.ConvsGroup[0].TS <= 0 {
				t.Error("missing mark timestamp")
				return
			}
			checkWireJSON(t, []byte(env.Param), strings.ReplaceAll(expected, "TIME", fmt.Sprint(value.ConvsGroup[0].TS)))
		}
		fmt.Fprint(w, `{"error_code":0,"data":{}}`)
	}))
	defer server.Close()
	c := newServiceTestClient(t, server.URL)
	defer c.Close()
	c.http.SetIdentity("fixture", "test-pc", 1)
	targets := []UnreadMarkTarget{{TargetID: "g12", IsGroup: true}, {TargetID: "45"}, {TargetID: "12", IsGroup: true}}
	if _, err := c.Conv.GetUnreadMarks(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Conv.AddUnreadMark(t.Context(), targets); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Conv.RemoveUnreadMark(t.Context(), targets); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Conv.AddUnreadMark(t.Context(), nil); err == nil {
		t.Fatal("empty target list accepted")
	}
}
