package client

// PhoneSyncConfig contains server feature flags and per-stage timeouts for
// phone message sync. The EnabledSet fields distinguish an explicit
// server decision from a session that has not received the corresponding flag.
type PhoneSyncConfig struct {
	BackupEnabled           bool           `json:"backup_enabled,omitempty"`
	BackupTTLMS             int64          `json:"backup_ttl_ms,omitempty"`
	V2ManualQuery           PhoneSyncQuery `json:"v2_manual_query,omitzero"`
	V2AutoQuery             PhoneSyncQuery `json:"v2_auto_query,omitzero"`
	LegacyEnabled           bool           `json:"legacy_enabled"`
	LegacyEnabledSet        bool           `json:"legacy_enabled_set"`
	LegacyOffFeature        bool           `json:"legacy_off_feature"`
	LegacyManualEnabled     bool           `json:"legacy_manual_enabled"`
	LegacyFirstLoginEnabled bool           `json:"legacy_first_login_enabled"`
	LegacyOverQueueEnabled  bool           `json:"legacy_over_queue_enabled"`
	V2Enabled               bool           `json:"v2_enabled"`
	V2EnabledSet            bool           `json:"v2_enabled_set"`
	V2SettingEnabled        bool           `json:"v2_setting_enabled"`
	V2AutoSyncEnabled       bool           `json:"v2_auto_sync_enabled"`
	LegacyConfirmSeconds    int            `json:"legacy_confirm_seconds,omitempty"`
	LegacyWaitDBSeconds     int            `json:"legacy_wait_db_seconds,omitempty"`
	V2ManualConfirmMS       int            `json:"v2_manual_confirm_ms,omitempty"`
	V2AutoConfirmMS         int            `json:"v2_auto_confirm_ms,omitempty"`
	V2PausedMS              int            `json:"v2_paused_ms,omitempty"`
	// PC 26.12.20 sync_2_pc. Retry only missing scopes after a batch
	// timeout. Omitted configuration disables grouped re-preparation.
	V2RePrepareMaxRounds    int  `json:"v2_re_prepare_max_rounds,omitempty"`
	V2ResetWaitAfterIdle    bool `json:"v2_reset_wait_after_idle,omitempty"`
	V2ManualBatchMS         int  `json:"v2_manual_batch_ms,omitempty"`
	V2AutoBatchMS           int  `json:"v2_auto_batch_ms,omitempty"`
	V2ManualWakeMS          int  `json:"v2_manual_wake_ms,omitempty"`
	V2AutoWakeMS            int  `json:"v2_auto_wake_ms,omitempty"`
	V2ConversationBatchSize int  `json:"v2_conversation_batch_size,omitempty"`
	V2TransferBatchSize     int  `json:"v2_transfer_batch_size,omitempty"`
}

// PhoneSyncQuery describes the remote preparation ranges for one source.
// -1 requests all available history, while a count of 0 disables that stage.
// Configured distinguishes an old cached session with missing fields.
type PhoneSyncQuery struct {
	Configured              bool `json:"configured"`
	ConversationLimit       int  `json:"conversation_limit"`
	ConversationDays        int  `json:"conversation_days"`
	MessagesPerConversation int  `json:"messages_per_conversation"`
	MessageDays             int  `json:"message_days"`
}

func defaultPhoneSyncQuery() PhoneSyncQuery {
	return PhoneSyncQuery{Configured: true, ConversationLimit: -1, ConversationDays: -1, MessagesPerConversation: -1, MessageDays: -1}
}

func (q PhoneSyncQuery) normalized() PhoneSyncQuery {
	if !q.Configured {
		return defaultPhoneSyncQuery()
	}
	for _, n := range []*int{&q.ConversationLimit, &q.MessagesPerConversation} {
		if *n < -1 || *n > 2147483647 {
			*n = -1
		}
	}
	for _, n := range []*int{&q.ConversationDays, &q.MessageDays} {
		if *n < -1 || *n > 36500 {
			*n = -1
		}
	}
	return q
}

func defaultPhoneSyncConfig() PhoneSyncConfig {
	// The upstream cross_setting defaults omit the legacy global enable flag.
	// sync_2_pc defaults global enable to false; source gates default to true.
	return PhoneSyncConfig{
		BackupTTLMS:   259200000,
		V2ManualQuery: defaultPhoneSyncQuery(), V2AutoQuery: defaultPhoneSyncQuery(),
		LegacyManualEnabled:     true,
		LegacyFirstLoginEnabled: true,
		LegacyOverQueueEnabled:  true,
		V2SettingEnabled:        true,
		V2AutoSyncEnabled:       true,
		LegacyConfirmSeconds:    180,
		LegacyWaitDBSeconds:     600,
		V2ManualConfirmMS:       600000,
		V2AutoConfirmMS:         600000,
		V2PausedMS:              600000,
		V2ManualBatchMS:         10000,
		V2AutoBatchMS:           10000,
		V2ManualWakeMS:          180000,
		V2AutoWakeMS:            180000,
		V2ConversationBatchSize: 1000,
		V2TransferBatchSize:     SyncV2DefaultBatchSize,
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
	return c.session.PhoneSync.withTimeoutDefaults()
}

// Sessions saved before timeouts were persisted contain zeros. Bound server
// values before converting to time.Duration, including after a cache reload.
func (p PhoneSyncConfig) withTimeoutDefaults() PhoneSyncConfig {
	d := defaultPhoneSyncConfig()
	if p.BackupTTLMS < 1000 || p.BackupTTLMS > 31536000000 {
		p.BackupTTLMS = d.BackupTTLMS
	}
	if p.V2RePrepareMaxRounds < 0 || p.V2RePrepareMaxRounds > 3 {
		p.V2RePrepareMaxRounds = 0
	}
	p.V2ManualQuery = p.V2ManualQuery.normalized()
	p.V2AutoQuery = p.V2AutoQuery.normalized()
	for _, v := range []struct {
		field           *int
		fallback, units int
	}{
		{&p.LegacyConfirmSeconds, d.LegacyConfirmSeconds, 1},
		{&p.LegacyWaitDBSeconds, d.LegacyWaitDBSeconds, 1},
		{&p.V2ManualConfirmMS, d.V2ManualConfirmMS, 1000},
		{&p.V2AutoConfirmMS, d.V2AutoConfirmMS, 1000},
		{&p.V2PausedMS, d.V2PausedMS, 1000},
		{&p.V2ManualBatchMS, d.V2ManualBatchMS, 1000},
		{&p.V2AutoBatchMS, d.V2AutoBatchMS, 1000},
		{&p.V2ManualWakeMS, d.V2ManualWakeMS, 1000},
		{&p.V2AutoWakeMS, d.V2AutoWakeMS, 1000},
	} {
		if *v.field < v.units || *v.field > 86400*v.units {
			*v.field = v.fallback
		}
	}
	if p.V2ConversationBatchSize < 1 || p.V2ConversationBatchSize > 10000 {
		p.V2ConversationBatchSize = d.V2ConversationBatchSize
	}
	if p.V2TransferBatchSize < 50 || p.V2TransferBatchSize > 10000 {
		p.V2TransferBatchSize = d.V2TransferBatchSize
	}
	return p
}

func phoneTimeoutValue(raw any, units int) (int, bool) {
	return serverConfigInt(raw, units, 86400*units)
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
	backup, _ := features["backup_msg"].(map[string]any)
	if legacy == nil && v2 == nil && backup == nil {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	merged := defaultPhoneSyncConfig()
	if c.session.PhoneSync != nil {
		merged = c.session.PhoneSync.withTimeoutDefaults()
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
	// Backup is opt-in. PC's advanced config defaults to off and three days.
	// The retention time is a JSON number, in milliseconds, up to one year.
	if enabled, ok := backup["enabled"].(bool); ok {
		merged.BackupEnabled, changed = enabled, true
	}
	if ttl, ok := backup["backup_ttl_ms"].(float64); ok && ttl >= 1000 && ttl <= 31536000000 && ttl == float64(int64(ttl)) {
		merged.BackupTTLMS, changed = int64(ttl), true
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
	manualSync, _ := v2["manual_sync"].(map[string]any)
	query := func(src map[string]any, dst *PhoneSyncQuery) {
		list, _ := src["sync_conv_list"].(map[string]any)
		messages, _ := src["sync_all_remaining_msg"].(map[string]any)
		for _, field := range []struct {
			raw any
			out *int
			max int
		}{
			{list["max_number_of_conv"], &dst.ConversationLimit, 2147483647},
			{list["max_time_range_d"], &dst.ConversationDays, 36500},
			{messages["max_number_of_msg_per_conv"], &dst.MessagesPerConversation, 2147483647},
			{messages["max_time_range_d"], &dst.MessageDays, 36500},
		} {
			if n, ok := serverConfigInt(field.raw, -1, field.max); ok {
				*field.out = n
				changed = true
			}
		}
	}
	query(manualSync, &merged.V2ManualQuery)
	query(autoSync, &merged.V2AutoQuery)
	timeout := func(raw any, dst *int, units int) {
		if value, ok := phoneTimeoutValue(raw, units); ok {
			*dst, changed = value, true
		}
	}
	timeout(legacy["cfTimeout"], &merged.LegacyConfirmSeconds, 1)
	timeout(legacy["waitDbTimeout"], &merged.LegacyWaitDBSeconds, 1)
	timeout(manualSync["awaiting_mobile_timeout_ms"], &merged.V2ManualConfirmMS, 1000)
	timeout(autoSync["awaiting_mobile_timeout_ms"], &merged.V2AutoConfirmMS, 1000)
	timeout(v2["sync_paused_timeout_ms"], &merged.V2PausedMS, 1000)
	// The receiver uses different timers after confirmation and after a
	// wake-up request. Both are expressed in milliseconds in sync_2_pc.
	timeout(manualSync["batch_timeout"], &merged.V2ManualBatchMS, 1000)
	timeout(autoSync["batch_timeout"], &merged.V2AutoBatchMS, 1000)
	timeout(manualSync["wakeup_timeout"], &merged.V2ManualWakeMS, 1000)
	timeout(autoSync["wakeup_timeout"], &merged.V2AutoWakeMS, 1000)
	if value, ok := serverConfigInt(v2["sync_re_prepare_max_rounds"], 0, 3); ok {
		merged.V2RePrepareMaxRounds, changed = value, true
	}
	// The PC default is keep=true, so an old session's zero value
	// must also preserve elapsed active time.
	if keep, ok := v2["sync_keep_batch_wait_across_idle"].(bool); ok {
		merged.V2ResetWaitAfterIdle, changed = !keep, true
	}
	if value, ok := phoneTimeoutValue(v2["conversations_batch_size"], 1); ok && value <= 10000 {
		merged.V2ConversationBatchSize, changed = value, true
	}
	if value, ok := phoneTimeoutValue(v2["transfer_batch_size"], 1); ok && value >= 50 && value <= 10000 {
		merged.V2TransferBatchSize, changed = value, true
	}
	if changed {
		// Replace rather than mutate a config already handed to a snapshot.
		c.session.PhoneSync = &merged
	}
}
