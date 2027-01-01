package client

import (
	"encoding/json"
	"testing"
)

func TestScreenshotSendToMeGate(t *testing.T) {
	var c Client
	if c.ChatDisplayConfig().SendToMeEnabled {
		t.Fatal("the screenshot action requires chat settings")
	}
	for _, tc := range []struct {
		key  string
		chat map[string]any
		want bool
	}{
		{"settings", map[string]any{}, true},
		{"setttings", map[string]any{"enable_send2me": "0"}, false},
		{"settings", map[string]any{"enable_send2me": 1}, true},
		{"settings", map[string]any{"enable_send2me": false}, false},
		{"setttings", map[string]any{"enable_send2me": "1"}, true},
	} {
		c.ingestServerInfoConfig(map[string]any{tc.key: map[string]any{"chat": tc.chat}})
		if got := c.ChatDisplayConfig().SendToMeEnabled; got != tc.want {
			t.Fatalf("%s %v: enabled=%t", tc.key, tc.chat, got)
		}
	}
	raw, err := json.Marshal(c.session)
	if err != nil {
		t.Fatal(err)
	}
	var restored Client
	if err := json.Unmarshal(raw, &restored.session); err != nil || !restored.ChatDisplayConfig().SendToMeEnabled {
		t.Fatalf("missing screenshot setting after restore: %v", err)
	}
}
