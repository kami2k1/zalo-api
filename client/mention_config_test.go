package client

import (
	"encoding/json"
	"testing"
)

func TestMentionAllLimitDefaultZeroAndAccountRestore(t *testing.T) {
	var c Client
	c.session.ChatDisplay = ChatDisplayConfig{CommunityThreshold: 100, MaxGroupSeen: 20}
	if got := c.ChatDisplayConfig().MaxMemberMentionAll; got != 99 {
		t.Fatalf("before config, got %d", got)
	}
	for _, tc := range []struct {
		key   string
		value any
		want  int
	}{
		{"settings", "75", 75}, {"setttings", 0, 0}, {"setttings", 3.7, 0}, {"setttings", -1, 0}, {"setttings", nil, 0},
	} {
		c.ingestServerInfoConfig(map[string]any{tc.key: map[string]any{"features": map[string]any{"max_member_mention_all": tc.value}}})
		if cfg := c.ChatDisplayConfig(); !cfg.MentionAllConfigured || cfg.MaxMemberMentionAll != tc.want {
			t.Fatalf("after %v, got %+v", tc.value, cfg)
		}
	}
	raw, err := json.Marshal(c.session)
	if err != nil {
		t.Fatal(err)
	}
	var restored Client
	if err := json.Unmarshal(raw, &restored.session); err != nil {
		t.Fatal(err)
	}
	if restored.ChatDisplayConfig().MaxMemberMentionAll != 0 || (&Client{}).ChatDisplayConfig().MaxMemberMentionAll != 99 {
		t.Fatal("explicit zero was lost or leaked to another account")
	}
}
