package client

import (
	"encoding/json"
	"testing"
)

func TestOnlyAdminChatSettingIsAccountScoped(t *testing.T) {
	var c Client
	if c.ChatDisplayConfig().OnlyAdminChatDisabled {
		t.Fatal("missing account flags disabled the PC group send restriction")
	}
	apply := func(key string, value any) {
		c.ingestServerInfoConfig(map[string]any{key: map[string]any{"features": map[string]any{
			"only_admin_chat_setting": map[string]any{"enable_only_admin_chat_setting": value},
		}}})
	}
	apply("setttings", 0)
	apply("settings", "invalid")
	raw, err := json.Marshal(c.session)
	if err != nil {
		t.Fatal(err)
	}
	var next Client
	if err := json.Unmarshal(raw, &next.session); err != nil {
		t.Fatal(err)
	}
	if !next.ChatDisplayConfig().OnlyAdminChatDisabled || (&Client{}).ChatDisplayConfig().OnlyAdminChatDisabled {
		t.Fatal("explicit zero was lost or leaked to a different account")
	}
	apply("settings", "1")
	if c.ChatDisplayConfig().OnlyAdminChatDisabled {
		t.Fatal("server could not re-enable group send restrictions")
	}
}
