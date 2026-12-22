package zalo

// PhoneSyncConfig contains only the server feature flags used to choose the
// phone message-sync protocol. The EnabledSet fields distinguish an explicit
// server decision from a session that has not received the corresponding flag.
type PhoneSyncConfig struct {
	LegacyEnabled           bool `json:"legacy_enabled"`
	LegacyEnabledSet        bool `json:"legacy_enabled_set"`
	LegacyOffFeature        bool `json:"legacy_off_feature"`
	LegacyManualEnabled     bool `json:"legacy_manual_enabled"`
	LegacyFirstLoginEnabled bool `json:"legacy_first_login_enabled"`
	LegacyOverQueueEnabled  bool `json:"legacy_over_queue_enabled"`
	V2Enabled               bool `json:"v2_enabled"`
	V2EnabledSet            bool `json:"v2_enabled_set"`
	V2SettingEnabled        bool `json:"v2_setting_enabled"`
	V2AutoSyncEnabled       bool `json:"v2_auto_sync_enabled"`
}

func defaultPhoneSyncConfig() PhoneSyncConfig {
	// The upstream cross_setting defaults omit the legacy global enable flag.
	// sync_2_pc defaults global enable to false; source gates default to true.
	return PhoneSyncConfig{
		LegacyManualEnabled:     true,
		LegacyFirstLoginEnabled: true,
		LegacyOverQueueEnabled:  true,
		V2SettingEnabled:        true,
		V2AutoSyncEnabled:       true,
	}
}

// PhoneSyncConfig returns a value copy of the current server sync flags. A
// caller must check EnabledSet before treating a missing flag as server policy.
// Settings and automatic sync have separate V2 gates; other V2 sources use the
// global enable flag. Legacy settings uses the global gate, whereas manual,
// first-login and queue-overflow sources have their own gates.
func (c *Client) PhoneSyncConfig() PhoneSyncConfig {
	if c == nil {
		return defaultPhoneSyncConfig()
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.session.PhoneSync == nil {
		return defaultPhoneSyncConfig()
	}
	return *c.session.PhoneSync
}

func clonePhoneSyncConfig(config *PhoneSyncConfig) *PhoneSyncConfig {
	if config == nil {
		return nil
	}
	cloned := *config
	return &cloned
}

func (c *Client) ingestPhoneSyncConfig(config map[string]any) {
	// AdvancedRemoteConfigs.serverConfigs uses the misspelled setttings field
	// first, then settings. An existing empty features object also takes priority.
	var features map[string]any
	for _, key := range []string{"setttings", "settings"} {
		settings, _ := config[key].(map[string]any)
		if raw := settings["features"]; raw != nil {
			features, _ = raw.(map[string]any)
			break
		}
	}
	v2, _ := features["sync_2_pc"].(map[string]any)

	// Login config reads settings.features.cross_setting, with a legacy
	// settings.cross_setting fallback. getServerInfo uses setttings.features.
	settings, _ := config["settings"].(map[string]any)
	regularFeatures, _ := settings["features"].(map[string]any)
	legacyRaw := regularFeatures["cross_setting"]
	if legacyRaw == nil {
		legacyRaw = settings["cross_setting"]
	}
	if legacyRaw == nil {
		typoSettings, _ := config["setttings"].(map[string]any)
		typoFeatures, _ := typoSettings["features"].(map[string]any)
		legacyRaw = typoFeatures["cross_setting"]
	}
	legacy, _ := legacyRaw.(map[string]any)
	if legacy == nil && v2 == nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	merged := defaultPhoneSyncConfig()
	if c.session.PhoneSync != nil {
		merged = *c.session.PhoneSync
	}
	changed := false
	apply := func(raw any, dst *bool, present *bool) {
		if value, ok := parseServerConfigBool(raw); ok {
			*dst = value
			if present != nil {
				*present = true
			}
			changed = true
		}
	}
	apply(legacy["enable"], &merged.LegacyEnabled, &merged.LegacyEnabledSet)
	apply(legacy["offFeature"], &merged.LegacyOffFeature, nil)
	apply(legacy["enableManual"], &merged.LegacyManualEnabled, nil)
	apply(legacy["enableFirstTimeUse"], &merged.LegacyFirstLoginEnabled, nil)
	apply(legacy["enableOverQueue"], &merged.LegacyOverQueueEnabled, nil)
	apply(v2["enable"], &merged.V2Enabled, &merged.V2EnabledSet)
	apply(v2["enable_on_sync_source_setting"], &merged.V2SettingEnabled, nil)
	autoSync, _ := v2["auto_sync"].(map[string]any)
	apply(autoSync["enable"], &merged.V2AutoSyncEnabled, nil)
	if changed {
		// Replace rather than mutate a config already handed to a snapshot.
		c.session.PhoneSync = &merged
	}
}
