package client

// ChatDisplayConfig is a per-account copy of the renderer's input and
// group status settings. Zero is a valid sticker limit and debounce delay.
type ChatDisplayConfig struct {
	DisableExcelPastePrompt  bool `json:"disable_excel_paste_prompt,omitempty"`
	AutoScrollPixels         int  `json:"auto_scroll_pixels,omitempty"`
	AutoScrollConfigured     bool `json:"auto_scroll_configured,omitempty"`
	SendToMeEnabled          bool `json:"send_to_me_enabled,omitempty"`
	RecentSearchSync         bool `json:"recent_search_sync,omitempty"`
	RecentSearchContactLimit int  `json:"recent_search_contact_limit"`
	RecentSearchKeywordLimit int  `json:"recent_search_keyword_limit"`
	RecentSearchConfigured   bool `json:"recent_search_configured,omitempty"`
	SuggestedStickers        int  `json:"suggested_stickers"`
	SuggestionDebounceMS     int  `json:"suggestion_debounce_ms"`
	MaxMemberMentionAll      int  `json:"max_member_mention_all"`
	MentionAllConfigured     bool `json:"mention_all_configured,omitempty"`
	GroupTopicsEnabled       bool `json:"group_topics_enabled,omitempty"`
	CommonGroupsProfile      bool `json:"common_groups_profile,omitempty"`
	CommonGroupsFriendList   bool `json:"common_groups_friend_list,omitempty"`
	OnlyAdminChatDisabled    bool `json:"only_admin_chat_disabled,omitempty"`
	MaxGroupSeen             int  `json:"max_group_seen"`
	CommunityEnabled         bool `json:"community_enabled"`
	CommunityThreshold       int  `json:"community_threshold"`
	DatePickerV2             bool `json:"date_picker_v2,omitempty"`
	DatePickerDisablePresets bool `json:"date_picker_disable_presets,omitempty"`

	PhotoOCR           PhotoOCRConfig     `json:"photo_ocr,omitzero"`
	NotificationTiming NotificationTiming `json:"notification_timing,omitzero"`
	InChatSearch       InChatSearchConfig `json:"in_chat_search,omitzero"`
}

func defaultChatDisplayConfig() ChatDisplayConfig {
	// The active composer uses sticker_post_typing.debounce (211001),
	// independently of the older sticker_suggest_delay setting.
	return ChatDisplayConfig{RecentSearchContactLimit: 5, RecentSearchKeywordLimit: 5, SuggestedStickers: 9, SuggestionDebounceMS: 250,
		MaxMemberMentionAll: 99, MaxGroupSeen: 20, CommunityEnabled: true, CommunityThreshold: 100}
}

func (v ChatDisplayConfig) normalized() ChatDisplayConfig {
	d := defaultChatDisplayConfig()
	if v == (ChatDisplayConfig{}) {
		return d
	}
	// Existing session files predate the recent-search limits. An explicit
	// zero in an updated account's configuration hides that list.
	if (!v.RecentSearchConfigured && v.RecentSearchContactLimit == 0) || v.RecentSearchContactLimit < 0 || v.RecentSearchContactLimit > 1000 {
		v.RecentSearchContactLimit = d.RecentSearchContactLimit
	}
	if (!v.RecentSearchConfigured && v.RecentSearchKeywordLimit == 0) || v.RecentSearchKeywordLimit < 0 || v.RecentSearchKeywordLimit > 1000 {
		v.RecentSearchKeywordLimit = d.RecentSearchKeywordLimit
	}
	if v.CommunityThreshold < 2 || v.CommunityThreshold > 1000000 {
		v.CommunityThreshold = d.CommunityThreshold
	}
	// Older session files omit this setting. A supplied zero disables
	// @All, including for the group owner and administrators.
	if (!v.MentionAllConfigured && v.MaxMemberMentionAll == 0) || v.MaxMemberMentionAll < 0 || v.MaxMemberMentionAll > 1000000 {
		v.MaxMemberMentionAll = d.MaxMemberMentionAll
	}
	if v.MaxGroupSeen < 0 || v.MaxGroupSeen > 1000000 {
		v.MaxGroupSeen = d.MaxGroupSeen
	}
	if v.SuggestedStickers < 0 || v.SuggestedStickers > 128 {
		v.SuggestedStickers = d.SuggestedStickers
	}
	if v.SuggestionDebounceMS < 0 || v.SuggestionDebounceMS > 60000 {
		v.SuggestionDebounceMS = d.SuggestionDebounceMS
	}
	return v
}

// AutoScrollThreshold is the exclusive distance from the bottom at which
// incoming messages follow the latest row. Zero explicitly disables following.
func (v ChatDisplayConfig) AutoScrollThreshold() int {
	if !v.AutoScrollConfigured || v.AutoScrollPixels < 0 || v.AutoScrollPixels > 2147483647 {
		return 100
	}
	return v.AutoScrollPixels
}

// ChatDisplayConfig provides the PC defaults for clients without saved settings.
func (c *Client) ChatDisplayConfig() ChatDisplayConfig {
	if c == nil {
		return defaultChatDisplayConfig()
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.session.ChatDisplay.normalized()
}

func (c *Client) ingestChatDisplayConfig(config map[string]any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v := c.session.ChatDisplay.normalized()
	before := v
	for _, key := range []string{"settings", "setttings"} {
		settings, _ := config[key].(map[string]any)
		// The screenshot tool starts with Send to Me unavailable. Once
		// settings.chat exists the PC enables it unless explicitly disabled.
		if chat, ok := settings["chat"].(map[string]any); ok && chat != nil {
			if raw, present := chat["enable_send2me"]; !present {
				v.SendToMeEnabled = true
			} else if enabled, valid := parseServerConfigBool(raw); valid {
				v.SendToMeEnabled = enabled
			}
		}
		features, _ := settings["features"].(map[string]any)
		// PC 26.12.20 advanced remote config uses a case-sensitive UI key.
		list, _ := features["chat_list"].(map[string]any)
		ui, _ := list["UI"].(map[string]any)
		behavior, _ := ui["behavior"].(map[string]any)
		auto, _ := behavior["auto_scroll_to_bottom"].(map[string]any)
		raw := auto["receiving_new_messages"]
		if _, text := raw.(string); !text {
			if pixels, ok := serverConfigInt(raw, 0, 2147483647); ok {
				v.AutoScrollPixels, v.AutoScrollConfigured = pixels, true
			}
		}
		// PC 26.12.20 reads date_picker_filter from server-info. Its
		// renderer compares both switches with true (not truthiness).
		if key == "setttings" {
			v.InChatSearch.update(features)
			// PC defaults to allowing an Excel paste choice. Only server-info
			// updates this feature, independently of the user's preferred format.
			if enabled, ok := parseServerConfigBool(features["enable_popup_copy_excel"]); ok {
				v.DisableExcelPastePrompt = !enabled
			}
			picker, _ := features["date_picker_filter"].(map[string]any)
			if b, ok := picker["enable_v2"].(bool); ok {
				v.DatePickerV2 = b
			}
			if b, ok := picker["enable_presets"].(bool); ok {
				v.DatePickerDisablePresets = !b
			}
		}
		// Both authen-info and server-info feed the remote notification cache.
		if raw, ok := features["zocr"].(map[string]any); ok {
			v.PhotoOCR.merge(raw)
		}
		if raw, ok := features["out_app_notification"].(map[string]any); ok {
			v.NotificationTiming.merge(raw)
		}
		if common, ok := features["common_gr"].(map[string]any); ok {
			if flag, valid := serverConfigInt(common["profile"], 0, 1); valid {
				v.CommonGroupsProfile = flag == 1
			}
			if flag, valid := serverConfigInt(common["fr_list"], 0, 1); valid {
				v.CommonGroupsFriendList = flag == 1
			}
		}
		// Renderer 334771-80 applies these controls. enable_kw is not
		// assigned by this loader and stays disabled in this PC release.
		recent, _ := features["sync_recent_search"].(map[string]any)
		if b, ok := parseServerConfigBool(recent["enable_sync"]); ok {
			v.RecentSearchSync = b
		}
		if n, ok := serverConfigInt(recent["num_item_db"], 0, 1000); ok {
			v.RecentSearchContactLimit = n
			v.RecentSearchConfigured = true
		}
		if n, ok := serverConfigInt(recent["num_item_kw"], 0, 1000); ok {
			v.RecentSearchKeywordLimit = n
			v.RecentSearchConfigured = true
		}
		topics, _ := features["group_topics"].(map[string]any)
		if b, ok := parseServerConfigBool(topics["enable"]); ok {
			v.GroupTopicsEnabled = b
		}
		shortcuts, _ := features["shortcut_suggest_config"].(map[string]any)
		post, _ := features["sticker_post_typing"].(map[string]any)
		adminChat, _ := features["only_admin_chat_setting"].(map[string]any)
		// The renderer defaults to enabled. Keep that default for sessions
		// created before this switch was persisted.
		if b, ok := parseServerConfigBool(adminChat["enable_only_admin_chat_setting"]); ok {
			v.OnlyAdminChatDisabled = !b
		}
		privacy, _ := features["group_privacy"].(map[string]any)
		community, _ := privacy["community"].(map[string]any)
		if n, ok := serverConfigInt(shortcuts["sticker_display"], 0, 128); ok {
			v.SuggestedStickers = n
		}
		if n, ok := serverConfigInt(post["debounce"], 0, 60000); ok {
			v.SuggestionDebounceMS = n
		}
		if n, ok := serverConfigInt(features["max_member_mention_all"], 0, 1000000); ok {
			v.MaxMemberMentionAll = n
			v.MentionAllConfigured = true
		}
		if n, ok := serverConfigInt(features["max_member_group_show_seen"], 0, 1000000); ok {
			v.MaxGroupSeen = n
		}
		if b, ok := parseServerConfigBool(community["enable"]); ok {
			v.CommunityEnabled = b
		}
		if n, ok := serverConfigInt(community["grouptype_threshold"], 2, 1000000); ok {
			v.CommunityThreshold = n
		}
	}
	if before != v {
		c.session.ChatDisplay = v
	}
}
