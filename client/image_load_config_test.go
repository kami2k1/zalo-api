package client

import (
	"encoding/json"
	"testing"
)

func TestImageLoadConfigMergeZeroAndRestore(t *testing.T) {
	c := &Client{}
	defaults := ImageLoadConfig{MaxServerProcessMS: 120000, NotReadyDelayMS: 8000, MaxRetries: 20}
	if c.ImageLoadConfig() != defaults || (*Client)(nil).ImageLoadConfig() != defaults {
		t.Fatal("legacy session should use PC defaults")
	}
	feed := func(raw string) {
		t.Helper()
		var data map[string]any
		if err := json.Unmarshal([]byte(raw), &data); err != nil {
			t.Fatal(err)
		}
		c.ingestServerInfoConfig(data)
	}
	feed(`{"settings":{"features":{"image":{"max_server_process_time":"45000","maxtry_all":4}}},"setttings":{"features":{"image":{"not_ready_delay":1200,"maxtry_all":3}}}}`)
	want := ImageLoadConfig{Configured: true, MaxServerProcessMS: 45000, NotReadyDelayMS: 1200, MaxRetries: 3}
	if got := c.ImageLoadConfig(); got != want {
		t.Fatalf("partial update: %+v", got)
	}
	feed(`{"settings":{"features":{"image":{"max_server_process_time":-1,"not_ready_delay":0.2,"maxtry_all":1001}}}}`)
	feed(`{"setttings":{"features":{"image":{"max_server_process_time":1e30,"not_ready_delay":true,"maxtry_all":"NaN"}}}}`)
	if got := c.ImageLoadConfig(); got != want {
		t.Fatalf("invalid value replaced an account override: %+v", got)
	}
	feed(`{"settings":{"features":{"image":{"max_server_process_time":0,"not_ready_delay":"0","maxtry_all":0}}}}`)
	data, err := json.Marshal(c.session)
	if err != nil {
		t.Fatal(err)
	}
	fresh := &Client{}
	if err := json.Unmarshal(data, &fresh.session); err != nil {
		t.Fatal(err)
	}
	if got := fresh.ImageLoadConfig(); got != (ImageLoadConfig{Configured: true}) {
		t.Fatalf("zero limits lost on restart: %+v", got)
	}
	fresh.session.ImageLoad = ImageLoadConfig{Configured: true, MaxRetries: -5, NotReadyDelayMS: 86400001, MaxServerProcessMS: -1}
	defaults.Configured = true
	if got := fresh.ImageLoadConfig(); got != defaults {
		t.Fatalf("invalid restored policy %+v", got)
	}
}
