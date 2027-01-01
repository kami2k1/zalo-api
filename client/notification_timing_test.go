package client

import (
	"encoding/json"
	"testing"
)

func TestNotificationAndDateSettingsFollowRemoteEvents(t *testing.T) {
	c, err := NewClient(Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	reset := NotificationTiming{MinSoundIntervalMS: 5000, CloseAfterMS: 4500}
	if got := (*Client)(nil).NotificationTiming(); got != reset || c.NotificationTiming() != reset {
		t.Fatalf("missing default timing %+v", got)
	}
	load := func(js string) {
		t.Helper()
		var config map[string]any
		if err := json.Unmarshal([]byte(js), &config); err != nil {
			t.Fatal(err)
		}
		c.ingestServerInfoConfig(config)
	}
	load(`{"settings":{"features":{"date_picker_filter":{"enable_v2":true,"enable_presets":false},"out_app_notification":{"enable_improve_by_window_version":true,"min_sound_interval_per_user":0}}}}`)
	want := NotificationTiming{Configured: true, UseOSVersion: true, MinSoundIntervalMS: 0, CloseAfterMS: 4500}
	if d := c.ChatDisplayConfig(); d.DatePickerV2 || d.DatePickerDisablePresets || c.NotificationTiming() != want {
		t.Fatal("authentication should only change the notification cache")
	}
	load(`{"setttings":{"features":{"date_picker_filter":{"enable_v2":true,"enable_presets":false},"out_app_notification":{"time_out_to_close_noti_window":8200,"time_out_to_close_noti_other_platform":321}}}}`)
	want.CloseAfterMS = 8200
	if d := c.ChatDisplayConfig(); !d.DatePickerV2 || !d.DatePickerDisablePresets || c.NotificationTiming() != want {
		t.Fatalf("server update lost a switch %+v", d)
	}
	load(`{"setttings":{"features":{"date_picker_filter":{"enable_v2":"true","enable_presets":1},"out_app_notification":{"enable_improve_by_window_version":1,"min_sound_interval_per_user":-1,"time_out_to_close_noti_window":2147483648}}}}`)
	load(`{"settings":{"features":{"out_app_notification":{"min_sound_interval_per_user":"200","time_out_to_close_noti_window":3.5}}}}`)
	if d := c.ChatDisplayConfig(); !d.DatePickerV2 || !d.DatePickerDisablePresets || c.NotificationTiming() != want {
		t.Fatalf("malformed response replaced valid settings %+v", d)
	}
	load(`{"setttings":{"features":{"date_picker_filter":{"enable_presets":true},"out_app_notification":{"time_out_to_close_noti_window":0}}}}`)
	want.CloseAfterMS = 0
	saved, err := json.Marshal(c.Session())
	if err != nil {
		t.Fatal(err)
	}
	restored := &Client{}
	if err := json.Unmarshal(saved, &restored.session); err != nil {
		t.Fatal(err)
	}
	if d := restored.ChatDisplayConfig(); !d.DatePickerV2 || d.DatePickerDisablePresets || restored.NotificationTiming() != want {
		t.Fatal("restored session lost zero, presets or version")
	}
	c.Auth.resetSession()
	if d := c.ChatDisplayConfig(); d.DatePickerV2 || d.DatePickerDisablePresets || c.NotificationTiming() != reset {
		t.Fatal("configuration leaked across accounts")
	}
}

func TestNotificationTimingInvalidAndMissingFields(t *testing.T) {
	var n NotificationTiming
	n.merge(map[string]any{"unknown": true, "min_sound_interval_per_user": false})
	if n != (NotificationTiming{}) {
		t.Fatal("unrecognized features changed saved settings")
	}
	n.merge(map[string]any{"time_out_to_close_noti_window": json.Number("2147483647")})
	if !n.Configured || n.CloseAfterMS != maxNotificationDelayMS || n.MinSoundIntervalMS != 5000 {
		t.Fatalf("unexpected upper bound %+v", n)
	}
	n.MinSoundIntervalMS, n.CloseAfterMS = -1, -3
	if got := n.normalized(); got.MinSoundIntervalMS != 5000 || got.CloseAfterMS != 4500 {
		t.Fatalf("bad session values escaped normalization %+v", got)
	}
}
