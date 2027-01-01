package client

import (
	"encoding/json"
	"testing"
)

func TestCommonGroupsUseSeparateProfileAndContactFlags(t *testing.T) {
	c := &Client{}
	update := func(features map[string]any) ChatDisplayConfig {
		c.ingestServerInfoConfig(map[string]any{"setttings": map[string]any{"features": map[string]any{"common_gr": features}}})
		return c.ChatDisplayConfig()
	}
	if got := c.ChatDisplayConfig(); got.CommonGroupsProfile || got.CommonGroupsFriendList {
		t.Fatal("common_gr is off by default")
	}
	if got := update(map[string]any{"profile": 1, "fr_list": 0}); !got.CommonGroupsProfile || got.CommonGroupsFriendList {
		t.Fatal("profile switch was not independent")
	}
	if got := update(map[string]any{"profile": 2, "fr_list": "1"}); !got.CommonGroupsProfile || !got.CommonGroupsFriendList {
		t.Fatal("invalid profile override or missed list flag")
	}
	if got := update(map[string]any{"profile": 0}); got.CommonGroupsProfile || !got.CommonGroupsFriendList {
		t.Fatal("partial update clobbered friend list")
	}
}

func TestChatDisplayDefaultsPartialUpdatesAndRestore(t *testing.T) {
	c := &Client{}
	want := ChatDisplayConfig{MaxMemberMentionAll: 99, RecentSearchContactLimit: 5, RecentSearchKeywordLimit: 5, SuggestedStickers: 9, SuggestionDebounceMS: 250, MaxGroupSeen: 20, CommunityEnabled: true, CommunityThreshold: 100}
	if c.ChatDisplayConfig() != want || (*Client)(nil).ChatDisplayConfig() != want {
		t.Fatal("unexpected PC defaults")
	}
	read := func(raw string) {
		t.Helper()
		var data map[string]any
		if err := json.Unmarshal([]byte(raw), &data); err != nil {
			t.Fatal(err)
		}
		c.ingestServerInfoConfig(data)
	}
	read(`{"settings":{"features":{"sticker_post_typing":{"debounce":"370"},"shortcut_suggest_config":{"sticker_display":6},"group_privacy":{"community":{"grouptype_threshold":90}}}},"setttings":{"features":{"sticker_suggest_delay":88,"shortcut_suggest_config":{"sticker_display":3},"max_member_group_show_seen":"50","group_privacy":{"community":{"enable":0}}}}}`)
	want = ChatDisplayConfig{MaxMemberMentionAll: 99, RecentSearchContactLimit: 5, RecentSearchKeywordLimit: 5, SuggestedStickers: 3, SuggestionDebounceMS: 370, MaxGroupSeen: 50, CommunityThreshold: 90}
	if got := c.ChatDisplayConfig(); got != want {
		t.Fatalf("combined config %+v", got)
	}
	read(`{"setttings":{"features":{"shortcut_suggest_config":{"sticker_display":-2},"max_member_group_show_seen":0.5,"sticker_post_typing":{"debounce":-1},"group_privacy":{"community":{"grouptype_threshold":1}}}}}`)
	if got := c.ChatDisplayConfig(); got != want {
		t.Fatalf("invalid partial response changed config %+v", got)
	}
	read(`{"settings":{"features":{"sticker_post_typing":{"debounce":0},"shortcut_suggest_config":{"sticker_display":0},"max_member_group_show_seen":0}}}`)
	want.SuggestedStickers, want.SuggestionDebounceMS, want.MaxGroupSeen = 0, 0, 0
	data, err := json.Marshal(c.session)
	if err != nil {
		t.Fatal(err)
	}
	fresh := &Client{}
	if err := json.Unmarshal(data, &fresh.session); err != nil {
		t.Fatal(err)
	}
	if got := fresh.ChatDisplayConfig(); got != want {
		t.Fatalf("restore dropped explicit zero %+v", got)
	}
	if (&Client{}).ChatDisplayConfig() == want {
		t.Fatal("leaked between accounts")
	}
}

func TestChatAutoScrollThreshold(t *testing.T) {
	c := &Client{}
	if c.ChatDisplayConfig().AutoScrollThreshold() != 100 {
		t.Fatal("wrong default")
	}
	set := func(key string, raw any) int {
		policy := map[string]any{"receiving_new_messages": raw}
		list := map[string]any{"UI": map[string]any{"behavior": map[string]any{"auto_scroll_to_bottom": policy}}}
		c.ingestServerInfoConfig(map[string]any{key: map[string]any{"features": map[string]any{"chat_list": list}}})
		return c.ChatDisplayConfig().AutoScrollThreshold()
	}
	if set("settings", float64(47)) != 47 {
		t.Fatal("login override ignored")
	}
	for _, invalid := range []any{"75", false, -1, 0.5, nil, 1e20} {
		if set("setttings", invalid) != 47 {
			t.Fatalf("accepted %v", invalid)
		}
	}
	if set("setttings", float64(0)) != 0 {
		t.Fatal("cannot disable follow")
	}
	data, err := json.Marshal(c.session)
	if err != nil {
		t.Fatal(err)
	}
	fresh := &Client{}
	if err := json.Unmarshal(data, &fresh.session); err != nil {
		t.Fatal(err)
	}
	if fresh.ChatDisplayConfig().AutoScrollThreshold() != 0 || (*Client)(nil).ChatDisplayConfig().AutoScrollThreshold() != 100 {
		t.Fatal("incorrect restore or default")
	}
}
