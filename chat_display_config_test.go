package zalo

import (
	"encoding/json"
	"testing"
)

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
