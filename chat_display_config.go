package zalo

// ChatDisplayConfig is a per-account copy of the renderer's input and
// group status settings. Zero is a valid sticker limit and debounce delay.
type ChatDisplayConfig struct {
	SuggestedStickers    int  `json:"suggested_stickers"`
	SuggestionDebounceMS int  `json:"suggestion_debounce_ms"`
	MaxGroupSeen         int  `json:"max_group_seen"`
	CommunityEnabled     bool `json:"community_enabled"`
	CommunityThreshold   int  `json:"community_threshold"`
}

func defaultChatDisplayConfig() ChatDisplayConfig {
	// The active composer uses sticker_post_typing.debounce (211001),
	// independently of the older sticker_suggest_delay setting.
	return ChatDisplayConfig{SuggestedStickers: 9, SuggestionDebounceMS: 250,
		MaxGroupSeen: 20, CommunityEnabled: true, CommunityThreshold: 100}
}

func (v ChatDisplayConfig) normalized() ChatDisplayConfig {
	d := defaultChatDisplayConfig()
	if v == (ChatDisplayConfig{}) {
		return d
	}
	if v.CommunityThreshold < 2 || v.CommunityThreshold > 1000000 {
		v.CommunityThreshold = d.CommunityThreshold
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
		features, _ := settings["features"].(map[string]any)
		shortcuts, _ := features["shortcut_suggest_config"].(map[string]any)
		post, _ := features["sticker_post_typing"].(map[string]any)
		privacy, _ := features["group_privacy"].(map[string]any)
		community, _ := privacy["community"].(map[string]any)
		if n, ok := serverConfigInt(shortcuts["sticker_display"], 0, 128); ok {
			v.SuggestedStickers = n
		}
		if n, ok := serverConfigInt(post["debounce"], 0, 60000); ok {
			v.SuggestionDebounceMS = n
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
