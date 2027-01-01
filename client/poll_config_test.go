package client

import "testing"

func TestPollPinTopicsAccountSetting(t *testing.T) {
	var c Client
	if c.ChatDisplayConfig().GroupTopicsEnabled {
		t.Fatal("PC group_topics.enable defaults to zero")
	}
	for _, tc := range []struct {
		name string
		flag any
		want bool
	}{
		{"setttings", 1, true},
		{"settings", "invalid", true},
		{"settings", 0, false},
	} {
		c.ingestServerInfoConfig(map[string]any{tc.name: map[string]any{"features": map[string]any{"group_topics": map[string]any{"enable": tc.flag}}}})
		if c.ChatDisplayConfig().GroupTopicsEnabled != tc.want {
			t.Fatalf("flag=%v wanted enabled=%v", tc.flag, tc.want)
		}
	}
}
