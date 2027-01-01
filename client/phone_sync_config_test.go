package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestPhoneSyncConfigUnknownDefaults(t *testing.T) {
	var c *Client
	got := c.PhoneSyncConfig()
	if got.LegacyConfirmSeconds != 180 || got.LegacyWaitDBSeconds != 600 || got.V2ManualConfirmMS != 600000 || got.V2AutoConfirmMS != 600000 || got.V2PausedMS != 600000 || got.V2ManualBatchMS != 10000 || got.V2AutoBatchMS != 10000 || got.V2ManualWakeMS != 180000 || got.V2AutoWakeMS != 180000 {
		t.Fatalf("default sync timeouts differ from renderer: %+v", got)
	}
	if got.LegacyEnabledSet || got.V2EnabledSet || got.LegacyEnabled || got.V2Enabled {
		t.Fatalf("missing config must not enable a protocol: %+v", got)
	}
	if !got.LegacyManualEnabled || !got.LegacyFirstLoginEnabled || !got.LegacyOverQueueEnabled || !got.V2SettingEnabled || !got.V2AutoSyncEnabled {
		t.Fatalf("source defaults differ from upstream: %+v", got)
	}
}

func TestPhoneSyncTimeoutsMergeWithOldSession(t *testing.T) {
	c := &Client{}
	c.session.PhoneSync = &PhoneSyncConfig{LegacyEnabledSet: true, LegacyEnabled: true}
	if got := c.PhoneSyncConfig(); got.LegacyWaitDBSeconds != 600 || !got.LegacyEnabled {
		t.Fatalf("old session: %+v", got)
	}
	c.ingestPhoneSyncConfig(map[string]any{"setttings": map[string]any{"features": map[string]any{
		"cross_setting": map[string]any{"cfTimeout": "210", "waitDbTimeout": float64(900)},
		"sync_2_pc": map[string]any{
			"sync_paused_timeout_ms": json.Number("200000"),
			"manual_sync":            map[string]any{"awaiting_mobile_timeout_ms": 300000, "batch_timeout": 12000, "wakeup_timeout": 240000},
			"auto_sync":              map[string]any{"awaiting_mobile_timeout_ms": "500000", "batch_timeout": "13000", "wakeup_timeout": "250000"},
		},
	}}})
	got := c.PhoneSyncConfig()
	if got.LegacyConfirmSeconds != 210 || got.LegacyWaitDBSeconds != 900 || got.V2ManualConfirmMS != 300000 || got.V2AutoConfirmMS != 500000 || got.V2PausedMS != 200000 || got.V2ManualBatchMS != 12000 || got.V2AutoBatchMS != 13000 || got.V2ManualWakeMS != 240000 || got.V2AutoWakeMS != 250000 {
		t.Fatalf("server policy: %+v", got)
	}
	for _, bad := range []any{nil, 0, -1, 0.5, 900.5, true, "bad", "9007199254740992"} {
		c.ingestPhoneSyncConfig(map[string]any{"settings": map[string]any{"features": map[string]any{
			"cross_setting": map[string]any{"cfTimeout": bad, "waitDbTimeout": bad},
			"sync_2_pc":     map[string]any{"sync_paused_timeout_ms": bad},
		}}})
		if c.PhoneSyncConfig() != got {
			t.Fatalf("invalid value %v lost valid timeouts", bad)
		}
	}
}

func TestPhoneSyncConfigGetServerInfoWithoutDocumentNames(t *testing.T) {
	for _, settingsKey := range []string{"settings", "setttings"} {
		t.Run(settingsKey, func(t *testing.T) {
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/login/getServerInfo" {
					t.Errorf("unexpected path %q", r.URL.Path)
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"error_code": 0, "data": map[string]any{
					settingsKey: map[string]any{"features": map[string]any{
						"cross_setting": map[string]any{"enable": 1, "offFeature": false, "enableManual": 0, "enableFirstTimeUse": false, "enableOverQueue": false},
						"sync_2_pc":     map[string]any{"enable": true, "enable_on_sync_source_setting": false, "auto_sync": map[string]any{"enable": false}},
					}},
				}})
			}))
			defer server.Close()
			c, err := NewClient(Config{AuthDomain: server.URL, HTTPClient: server.Client()})
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			if _, err := c.Auth.GetServerInfo(context.Background()); err != nil {
				t.Fatal(err)
			}
			got := c.PhoneSyncConfig()
			if !got.LegacyEnabledSet || !got.LegacyEnabled || got.LegacyOffFeature || got.LegacyManualEnabled || got.LegacyFirstLoginEnabled || got.LegacyOverQueueEnabled {
				t.Fatalf("legacy flags not ingested: %+v", got)
			}
			if !got.V2EnabledSet || !got.V2Enabled || got.V2SettingEnabled || got.V2AutoSyncEnabled {
				t.Fatalf("V2 flags not ingested: %+v", got)
			}
		})
	}
}

func TestPhoneSyncConfigMergePrecedenceAndInvalidValues(t *testing.T) {
	c := &Client{}
	c.ingestServerInfoConfig(map[string]any{
		"setttings": map[string]any{"features": map[string]any{"sync_2_pc": map[string]any{"enable": false}}},
		"settings": map[string]any{
			"features":      map[string]any{"sync_2_pc": map[string]any{"enable": true}},
			"cross_setting": map[string]any{"enable": true, "enableManual": false},
		},
	})
	got := c.PhoneSyncConfig()
	if !got.V2EnabledSet || got.V2Enabled || !got.LegacyEnabledSet || !got.LegacyEnabled || got.LegacyManualEnabled {
		t.Fatalf("upstream source precedence not preserved: %+v", got)
	}
	c.ingestServerInfoConfig(map[string]any{"settings": map[string]any{"features": map[string]any{
		"cross_setting": map[string]any{"offFeature": true},
		"sync_2_pc":     map[string]any{"enable_on_sync_source_setting": false},
	}}})
	got = c.PhoneSyncConfig()
	if !got.LegacyEnabled || !got.LegacyOffFeature || got.LegacyManualEnabled || got.V2Enabled || got.V2SettingEnabled {
		t.Fatalf("partial server update discarded prior flags: %+v", got)
	}
	before := got
	c.ingestServerInfoConfig(map[string]any{"settings": map[string]any{"features": map[string]any{
		"cross_setting": nil, "sync_2_pc": "invalid",
	}}})
	if got = c.PhoneSyncConfig(); got != before {
		t.Fatalf("null or malformed objects changed selected flags: before=%+v after=%+v", before, got)
	}
	c.ingestServerInfoConfig(map[string]any{"settings": map[string]any{"features": map[string]any{
		"sync_2_pc": map[string]any{"enable": "invalid", "auto_sync": nil},
	}}})
	if got = c.PhoneSyncConfig(); got != before {
		t.Fatalf("malformed field changed valid config: before=%+v after=%+v", before, got)
	}
}

func TestPhoneSyncConfigPersistAndSnapshotIsolation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.json")
	c, err := NewClient(Config{SessionFile: path})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.ingestServerInfoConfig(map[string]any{"settings": map[string]any{"features": map[string]any{
		"sync_2_pc":     map[string]any{"enable": true, "enable_on_sync_source_setting": false, "sync_paused_timeout_ms": 120000},
		"cross_setting": map[string]any{"cfTimeout": 330, "waitDbTimeout": 965},
	}}})
	want := c.PhoneSyncConfig()
	snap := c.Session()
	if snap.PhoneSync == nil {
		t.Fatal("known sync flags absent from session snapshot")
	}
	snap.PhoneSync.V2Enabled = false
	if got := c.PhoneSyncConfig(); got != want {
		t.Fatalf("returned session aliases live flags: %+v", got)
	}
	if err := c.persistSession(); err != nil {
		t.Fatal(err)
	}
	reloaded, err := NewClient(Config{SessionFile: path})
	if err != nil {
		t.Fatal(err)
	}
	defer reloaded.Close()
	if got := reloaded.PhoneSyncConfig(); got != want {
		t.Fatalf("saved flags changed after reload: got=%+v want=%+v", got, want)
	}
}

func TestPhoneSyncConfigEmptyTypoFeaturesTakePrecedence(t *testing.T) {
	c := &Client{}
	c.ingestServerInfoConfig(map[string]any{
		"setttings": map[string]any{"features": map[string]any{}},
		"settings": map[string]any{"features": map[string]any{
			"sync_2_pc": map[string]any{"enable": true},
		}},
	})
	if got := c.PhoneSyncConfig(); got.V2EnabledSet || got.V2Enabled {
		t.Fatalf("empty higher-priority features object was skipped: %+v", got)
	}
}

func TestPhoneSyncConfigResetDoesNotLeakAcrossAccounts(t *testing.T) {
	c, err := NewClient(Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.ingestServerInfoConfig(map[string]any{"settings": map[string]any{"features": map[string]any{
		"sync_2_pc": map[string]any{"enable": true},
	}}})
	if !c.PhoneSyncConfig().V2EnabledSet {
		t.Fatal("test fixture did not ingest initial flags")
	}
	c.Auth.resetSession()
	if got := c.PhoneSyncConfig(); got.V2EnabledSet || got.V2Enabled || got.LegacyEnabledSet {
		t.Fatalf("account reset retained old account flags: %+v", got)
	}
}

func TestPhoneSyncRemotePreparationRanges(t *testing.T) {
	c := &Client{}
	c.session.PhoneSync = &PhoneSyncConfig{V2Enabled: true}
	if p := c.PhoneSyncConfig(); p.V2ManualQuery.ConversationLimit != -1 || p.V2AutoQuery.MessagesPerConversation != -1 {
		t.Fatal("old session must not disable sync")
	}
	c.ingestPhoneSyncConfig(map[string]any{"settings": map[string]any{"features": map[string]any{"sync_2_pc": map[string]any{
		"manual_sync": map[string]any{
			"sync_conv_list":         map[string]any{"max_number_of_conv": "2500", "max_time_range_d": float64(90)},
			"sync_all_remaining_msg": map[string]any{"max_number_of_msg_per_conv": json.Number("12000"), "max_time_range_d": "30"},
		},
		"auto_sync": map[string]any{"sync_conv_list": map[string]any{"max_number_of_conv": 0, "max_time_range_d": -9}},
	}}}})
	p := c.PhoneSyncConfig()
	if p.V2ManualQuery != (PhoneSyncQuery{Configured: true, ConversationLimit: 2500, ConversationDays: 90, MessagesPerConversation: 12000, MessageDays: 30}) || p.V2AutoQuery.ConversationLimit != 0 || p.V2AutoQuery.ConversationDays != -1 || p.V2AutoQuery.MessagesPerConversation != -1 {
		t.Fatalf("mixed source flags %+v", p)
	}
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var persisted PhoneSyncConfig
	if err := json.Unmarshal(raw, &persisted); err != nil || persisted.withTimeoutDefaults() != p {
		t.Fatal("query limits lost on session reload")
	}
}

func TestPhoneBackupVisibilityAndRetention(t *testing.T) {
	c := new(Client)
	if cfg := c.PhoneSyncConfig(); cfg.BackupEnabled || cfg.BackupTTLMS != 259200000 {
		t.Fatal(cfg)
	}
	push := func(backup map[string]any) {
		c.ingestServerInfoConfig(map[string]any{"setttings": map[string]any{"features": map[string]any{"backup_msg": backup}}})
	}
	push(map[string]any{"enabled": true, "backup_ttl_ms": float64(604800000)})
	push(map[string]any{"enabled": "invalid", "backup_ttl_ms": float64(-1)})
	cfg := c.PhoneSyncConfig()
	if !cfg.BackupEnabled || cfg.BackupTTLMS != 604800000 || cfg.V2EnabledSet || cfg.LegacyEnabledSet {
		t.Fatal(cfg)
	}
	snap := c.Session()
	push(map[string]any{"enabled": false, "backup_ttl_ms": float64(31536000000)})
	if v := c.PhoneSyncConfig(); v.BackupEnabled || v.BackupTTLMS != 31536000000 || !snap.PhoneSync.BackupEnabled || snap.PhoneSync.BackupTTLMS != 604800000 {
		t.Fatal(v)
	}
}

func TestSyncV2ReprepareAndTimeLedger(t *testing.T) {
	c := &Client{}
	apply := func(rounds, keep any) {
		c.ingestPhoneSyncConfig(map[string]any{"setttings": map[string]any{"features": map[string]any{"sync_2_pc": map[string]any{
			"sync_re_prepare_max_rounds": rounds, "sync_keep_batch_wait_across_idle": keep,
		}}}})
	}
	if cfg := c.PhoneSyncConfig(); cfg.V2RePrepareMaxRounds != 0 || cfg.V2ResetWaitAfterIdle {
		t.Fatal("incorrect defaults")
	}
	apply(float64(1), false)
	before := c.PhoneSyncConfig()
	if before.V2RePrepareMaxRounds != 1 || !before.V2ResetWaitAfterIdle {
		t.Fatal("did not apply server limits")
	}
	for _, bad := range []any{-1, 4, nil, 1.25, "invalid", true} {
		apply(bad, "false")
		if c.PhoneSyncConfig() != before {
			t.Fatalf("invalid setting %v changed policy", bad)
		}
	}
	apply(float64(3), true)
	raw, err := json.Marshal(c.PhoneSyncConfig())
	if err != nil {
		t.Fatal(err)
	}
	var p PhoneSyncConfig
	if json.Unmarshal(raw, &p) != nil || p.V2RePrepareMaxRounds != 3 || p.V2ResetWaitAfterIdle {
		t.Fatal("lost persisted settings")
	}
	apply(float64(0), nil)
	if c.PhoneSyncConfig().V2RePrepareMaxRounds != 0 {
		t.Fatal("explicit zero ignored")
	}
	p.V2RePrepareMaxRounds = 8
	if p.withTimeoutDefaults().V2RePrepareMaxRounds != 0 {
		t.Fatal("invalid cached rounds accepted")
	}
}
