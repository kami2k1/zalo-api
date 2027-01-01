package client

// InChatSearchConfig is the local conversation search policy for one account.
// The zero value selects the enhanced PC interface and phrase matching.
type InChatSearchConfig struct {
	LegacyUX       bool `json:"legacy_ux,omitempty"`
	LegacyMatching bool `json:"legacy_matching,omitempty"`
	MiniJump       bool `json:"mini_jump,omitempty"`
	MaxKeyword     int  `json:"max_kw_len,omitempty"`
	MaxPreview     int  `json:"max_preview_len,omitempty"`
	BonusPreview   int  `json:"bonus_preview_len,omitempty"`
	MaxFilePreview int  `json:"max_preview_file_len,omitempty"`
	MaxInitial     int  `json:"max_init_load,omitempty"`
	MaxMore        int  `json:"max_load_more,omitempty"`
	BonusMore      int  `json:"bonus_load_more,omitempty"`
}

func searchSetting(value any, min, max int) (int, bool) {
	if _, ok := value.(string); ok {
		return 0, false
	}
	return serverConfigInt(value, min, max)
}

func (s *InChatSearchConfig) update(features map[string]any) {
	// The legacy mini window and the new in-chat panel are independent.
	if legacy, ok := features["search_in_conv"].(map[string]any); ok {
		n, _ := searchSetting(legacy["btn_jump_minimode"], 0, 1)
		s.MiniJump = n == 1
	}
	message, ok := features["search_message"].(map[string]any)
	if !ok {
		return
	}
	// A new search_message replaces the whole validated section. An event
	// without search_message should not reset this account's current policy.
	*s = InChatSearchConfig{MiniJump: s.MiniJump}
	values, _ := message["in_chat"].(map[string]any)
	if n, ok := searchSetting(values["enable_ux_enhance"], 0, 1); ok {
		s.LegacyUX = n == 0
	}
	if n, ok := searchSetting(values["enable_matching_enhance"], 0, 1); ok {
		s.LegacyMatching = n == 0
	}
	set := func(name string, dst *int, max int) {
		if n, ok := searchSetting(values[name], 1, max); ok {
			*dst = n
		}
	}
	set("max_kw_len", &s.MaxKeyword, 1500)
	set("max_preview_len", &s.MaxPreview, 1500)
	set("bonus_preview_len", &s.BonusPreview, 1500)
	set("max_preview_file_len", &s.MaxFilePreview, 1500)
	set("max_init_load", &s.MaxInitial, 10000)
	set("max_load_more", &s.MaxMore, 10000)
	set("bonus_load_more", &s.BonusMore, 10000)
}

// InChatSearchConfig also normalizes sessions that predate these settings.
func (c *Client) InChatSearchConfig() InChatSearchConfig {
	s := c.ChatDisplayConfig().InChatSearch
	fallback := func(dst *int, max, def int) {
		if *dst < 1 || *dst > max {
			*dst = def
		}
	}
	fallback(&s.MaxKeyword, 1500, 100)
	fallback(&s.MaxPreview, 1500, 70)
	fallback(&s.BonusPreview, 1500, 30)
	fallback(&s.MaxFilePreview, 1500, 35)
	fallback(&s.MaxInitial, 10000, 5)
	fallback(&s.MaxMore, 10000, 50)
	fallback(&s.BonusMore, 10000, 5)
	return s
}
