package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/kami2k1/zalo-api/internal/crypto"
)

func TestChatTabSeparatePostAndTimeSwitch(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if r.URL.Path != "/api/subtab/seen" || r.Method != "POST" {
			t.Errorf("wrong endpoint %s %s", r.Method, r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Error(err)
			return
		}
		value := r.Form.Get("params")
		if !strings.HasPrefix(value, "$") {
			t.Error("missing subtab marker")
			return
		}
		raw, err := crypto.DecryptSessionString(value[1:], serviceTestSessionKey)
		if err != nil {
			t.Error(err)
			return
		}
		var data map[string]string
		if err = json.Unmarshal(raw, &data); err != nil || len(data) != 2 {
			t.Errorf("bad body %s", raw)
			return
		}
		if _, ok := data["imei"]; !ok {
			t.Error("missing imei")
		}
		want := `{"seens":[{"sct":1,"id":-1,"msgId":"9007199254740993"},{"sct":1,"id":0,"msgId":"23"}]}`
		if n == 2 {
			want = `{"seens":[{"sct":1,"id":-1,"msgId":"9007199254740993"},{"sct":3,"id":-1,"ts":"1234567890123"},{"sct":1,"id":0,"msgId":"23"}]}`
		}
		checkWireJSON(t, []byte(data["msgInfos"]), want)
		if n == 3 {
			fmt.Fprint(w, `{"error_code":0,"data":{"status":1}}`)
			return
		}
		fmt.Fprint(w, `{"error_code":0,"data":{"status":0}}`)
	}))
	defer server.Close()
	c := newServiceTestClient(t, server.URL)
	defer c.Close()
	in := []TabSeen{{Tab: ChatTabFocused, MessageID: "9007199254740993", TimestampMS: 1234567890123}, {Tab: ChatTabOther, MessageID: "23"}}
	for _, mask := range []int{0, 1, 2} {
		c.ingestServerInfoConfig(map[string]any{"setttings": map[string]any{"features": map[string]any{"unread_sub_chat_tab": map[string]any{"enable_seen_by_ts": mask}}}})
		err := c.Conv.MarkTabsSeen(t.Context(), in)
		if (err != nil) != (mask == 2) {
			t.Fatalf("mask %d err %v", mask, err)
		}
	}
	for _, bad := range [][]TabSeen{nil, {{Tab: 1, MessageID: "1"}}, {{Tab: 0, MessageID: "0"}}, {{Tab: 0, MessageID: "oops"}}, {in[0], in[0]}, {{Tab: -1, TimestampMS: 1}}} {
		if c.Conv.MarkTabsSeen(t.Context(), bad) == nil {
			t.Errorf("invalid receipt accepted %+v", bad)
		}
	}
	if calls.Load() != 3 {
		t.Errorf("sent %d requests", calls.Load())
	}
}

func TestChatTabSeenDecoding(t *testing.T) {
	for _, bad := range []string{`{"sct":1,"lastMsgId":"99"}`, `{"idTo":1,"sct":1,"lastMsgId":9}`, `{"idTo":0,"type":1,"sct":1,"lastMsgId":9}`, `{"idTo":"0","sct":2,"ts":5}`, `{"idTo":"0","sct":3,"ts":-1}`, `{"idTo":"0","sct":1,"msgId":5}`, `{"idTo":"0","sct":1,"lastMsgId":"00"}`} {
		if v, ok := DecodeTabSeen([]byte(bad)); ok {
			t.Errorf("invalid %s accepted %+v", bad, v)
		}
	}
	if v, ok := DecodeTabSeen([]byte(`{"idTo":-1,"sct":"1","type":2,"lastMsgId":9012345678901234567}`)); !ok || v.Tab != ChatTabFocused || v.MessageID != "9012345678901234567" {
		t.Errorf("lost decimal ID %+v", v)
	}
}

func TestOtherTabDotColorUsesAccountConfig(t *testing.T) {
	c := &Client{}
	for _, tc := range []struct {
		flag int
		gray bool
	}{{1, true}, {2, true}, {0, false}} {
		c.ingestReceiptConfig(map[string]any{"setttings": map[string]any{"features": map[string]any{"conv_unread_count": map[string]any{"apply_gray_dot_others_tab": tc.flag}}}})
		if c.ReceiptConfig().GrayOtherDot != tc.gray {
			t.Fatalf("unexpected color for %d", tc.flag)
		}
	}
}
