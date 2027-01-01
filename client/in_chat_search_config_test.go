package client

import (
	"encoding/json"
	"testing"
)

func TestInChatSearchSettingsAndBounds(t *testing.T) {
	client, err := NewClient(Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	want := InChatSearchConfig{MaxKeyword: 100, MaxPreview: 70, BonusPreview: 30, MaxFilePreview: 35, MaxInitial: 5, MaxMore: 50, BonusMore: 5}
	if (*Client)(nil).InChatSearchConfig() != want || client.InChatSearchConfig() != want {
		t.Fatal("expected enhanced search with PC defaults")
	}
	ingest := func(features string) {
		t.Helper()
		var data map[string]any
		if err := json.Unmarshal([]byte(features), &data); err != nil {
			t.Fatal(err)
		}
		client.ingestServerInfoConfig(map[string]any{"setttings": map[string]any{"features": data}})
	}
	ingest(`{"search_message":{"in_chat":{"max_kw_len":1,"max_preview_len":1500,"max_preview_file_len":65,"bonus_preview_len":15,"max_init_load":3,"max_load_more":10000,"bonus_load_more":10,"enable_ux_enhance":0,"enable_matching_enhance":1},"global":{"enable_matching_enhance":0,"max_preview_len":2}},"search_in_conv":{"btn_jump_minimode":1}}`)
	got := InChatSearchConfig{LegacyUX: true, MiniJump: true, MaxKeyword: 1, MaxPreview: 1500, MaxFilePreview: 65, BonusPreview: 15, MaxInitial: 3, MaxMore: 10000, BonusMore: 10}
	if cfg := client.InChatSearchConfig(); cfg != got {
		t.Fatalf("in-chat settings %+v", cfg)
	}
	ingest(`{"date_picker_filter":{"enable_v2":true}}`)
	data, err := json.Marshal(client.Session())
	if err != nil {
		t.Fatal(err)
	}
	next := &Client{}
	if err = json.Unmarshal(data, &next.session); err != nil {
		t.Fatal(err)
	}
	if next.InChatSearchConfig() != got {
		t.Fatal("unrelated update or restart changed settings")
	}
	ingest(`{"search_message":{"in_chat":{"max_kw_len":"900","max_preview_len":0,"max_preview_file_len":1501,"bonus_preview_len":-3,"max_init_load":0,"max_load_more":10001,"bonus_load_more":3.5,"enable_ux_enhance":2,"enable_matching_enhance":0}}}`)
	legacy := want
	legacy.MiniJump, legacy.LegacyMatching = true, true
	if cfg := client.InChatSearchConfig(); cfg != legacy {
		t.Fatalf("bad fallback %+v", cfg)
	}
	ingest(`{"search_in_conv":{"btn_jump_minimode":0}}`)
	legacy.MiniJump = false
	if cfg := client.InChatSearchConfig(); cfg != legacy {
		t.Fatal("mini mode flag clobbered matching")
	}
	client.Auth.resetSession()
	if client.InChatSearchConfig() != want {
		t.Fatal("search settings leaked across sessions")
	}
}

func TestInChatSearchLegacySessionInvalidValues(t *testing.T) {
	c := &Client{}
	c.session.ChatDisplay = defaultChatDisplayConfig()
	c.session.ChatDisplay.InChatSearch = InChatSearchConfig{MaxKeyword: -1, MaxInitial: 10001, MaxPreview: 1 << 22}
	if c.InChatSearchConfig() != (*Client)(nil).InChatSearchConfig() {
		t.Fatal("unbounded session settings")
	}
}
