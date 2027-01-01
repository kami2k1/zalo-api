package client

import (
	"encoding/json"
	"testing"
)

func TestPhotoOCRSettingsStayWithAccount(t *testing.T) {
	c, err := NewClient(Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	defaults := PhotoOCRConfig{MaxPixels: 1280, CacheEntries: 50}
	if (*Client)(nil).PhotoOCRConfig() != defaults || c.PhotoOCRConfig() != defaults {
		t.Fatal("new clients should not scan images implicitly")
	}
	apply := func(section, body string) {
		t.Helper()
		var features map[string]any
		if err := json.Unmarshal([]byte(body), &features); err != nil {
			t.Fatal(err)
		}
		c.ingestServerInfoConfig(map[string]any{section: map[string]any{"features": features}})
	}
	apply("settings", `{"zocr":{"screen_capture":{"is_enabled":true},"is_enabled":"true","max_pixel_size":"500","max_session_cache_entries":false,"context_menu_copy_selected":1}}`)
	if got := c.PhotoOCRConfig(); got != defaults {
		t.Fatalf("wrong types or screenshot changed viewer: %+v", got)
	}
	apply("settings", `{"zocr":{"is_enabled":true,"max_pixel_size":0,"max_session_cache_entries":8}}`)
	apply("setttings", `{"zocr":{"context_menu_copy_selected":true,"max_pixel_size":-1,"max_session_cache_entries":0}}`)
	apply("setttings", `{"image":{"maxtry_all":1}}`)
	want := PhotoOCRConfig{Configured: true, Enabled: true, MaxPixels: 0, CacheEntries: 8, CopySelected: true}
	if got := c.PhotoOCRConfig(); got != want {
		t.Fatalf("partial update %+v", got)
	}
	b, err := json.Marshal(c.Session())
	if err != nil {
		t.Fatal(err)
	}
	next := &Client{}
	if err = json.Unmarshal(b, &next.session); err != nil {
		t.Fatal(err)
	}
	if got := next.PhotoOCRConfig(); got != want {
		t.Fatalf("restart %+v", got)
	}
	apply("setttings", `{"zocr":{"is_enabled":false,"max_pixel_size":950,"max_session_cache_entries":3.5,"context_menu_copy_selected":false}}`)
	if got := c.PhotoOCRConfig(); got.Enabled || got.CopySelected || got.MaxPixels != 950 || got.CacheEntries != 8 {
		t.Fatalf("disable %+v", got)
	}
	c.Auth.resetSession()
	if c.PhotoOCRConfig() != defaults || next.PhotoOCRConfig() != want {
		t.Fatal("account isolation")
	}
}

func TestPhotoOCRInvalidPersistedSettings(t *testing.T) {
	cfg := PhotoOCRConfig{Configured: true, MaxPixels: -1, CacheEntries: 0}
	got := cfg.normalized()
	if got.MaxPixels != 1280 || got.CacheEntries != 50 || got.Enabled {
		t.Fatalf("legacy settings %+v", got)
	}
}
