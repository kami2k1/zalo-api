package client

import (
	"encoding/json"
	"slices"
	"testing"
	"time"
)

func TestSeenRetryPolicyDefaultsOverridesAndIsolation(t *testing.T) {
	c := &Client{}
	defaults := c.ReceiptConfig()
	if defaults.SeenRetryWindow() != 72*time.Hour || defaults.CanRetrySeenCode(114) || defaults.CanRetrySeenCode(-69) || !defaults.CanRetrySeenCode(504) {
		t.Fatal("desktop retry defaults")
	}
	update := func(spelling string, value map[string]any) {
		c.ingestServerInfoConfig(map[string]any{spelling: map[string]any{"features": map[string]any{"retry_send_seen": value}}})
	}
	update("setttings", map[string]any{"timeout": "37500", "not_retry": []any{"-14", json.Number("561"), float64(561)}})
	p := c.ReceiptConfig()
	if p.SeenRetryWindow() != 37500*time.Millisecond || p.CanRetrySeenCode(561) || p.CanRetrySeenCode(-14) || p.CanRetrySeenCode(114) || !p.CanRetrySeenCode(503) {
		t.Fatalf("bad override: %+v", p.SeenRetry)
	}
	p.SeenRetry.NotRetry[0] = 89
	p.SeenRetry.TimeoutMS = 0
	snapshot := c.Session()
	snapshot.Receipts.SeenRetry.NotRetry[0] = 99
	if c.ReceiptConfig().CanRetrySeenCode(-14) || c.ReceiptConfig().SeenRetryWindow() != 37500*time.Millisecond {
		t.Fatal("configuration aliased the session")
	}
	update("settings", map[string]any{"timeout": 1.234, "not_retry": []any{114.0, "bad"}})
	raw, err := json.Marshal(c.Session())
	if err != nil {
		t.Fatal(err)
	}
	var restored Client
	if err := json.Unmarshal(raw, &restored.session); err != nil {
		t.Fatal(err)
	}
	p = restored.ReceiptConfig()
	if p.SeenRetryWindow() != 37500*time.Millisecond || !slices.Equal(p.SeenRetry.NotRetry, []int{-14, 561}) {
		t.Fatal("partial config or restart lost validated policy")
	}
	update("settings", map[string]any{"timeout": 0})
	if c.ReceiptConfig().CanRetrySeenCode(500) || c.ReceiptConfig().SeenRetryWindow() != 0 {
		t.Fatal("explicit zero treated as missing")
	}
	update("settings", map[string]any{"timeout": 4000, "not_retry": []any{}})
	if !c.ReceiptConfig().CanRetrySeenCode(561) || c.ReceiptConfig().CanRetrySeenCode(-69) {
		t.Fatal("explicit empty list or terminal code")
	}
}
