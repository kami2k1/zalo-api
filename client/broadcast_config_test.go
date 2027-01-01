package client

import (
	"encoding/json"
	"testing"
)

func TestBroadcastAccountPackageAndDefaultLimits(t *testing.T) {
	c := &Client{}
	if cfg := c.BroadcastConfig(); cfg.MaxRecipients != 10 || cfg.PerDay != 3 || cfg.Configured || cfg.Attachments {
		t.Fatalf("incorrect fallback %+v", cfg)
	}
	var cfg map[string]any
	if err := json.Unmarshal([]byte(`{"setttings":{"features":{
		"broadcast":{"maxFriend":5,"maxTimesADay":"4","maxTimesAWeek":19,"maxTimesAMonth":60,"delayTime":15},
		"ba_config":{"ba_pkg_config":{"broadcast_msg":{"enable":{"0":0,"1":"1","2":1},
		"config":{"limit_conversations":{"1":12},"enable_broadcast_msg_file_photo":{"1":1,"2":0}}}}}
	}}}`), &cfg); err != nil {
		t.Fatal(err)
	}
	c.ingestServerInfoConfig(cfg)
	if v := c.BroadcastConfig(); !v.Configured || v.Enabled || v.MaxRecipients != 5 {
		t.Fatalf("default package %+v", v)
	}
	c.setBroadcastProfile([]byte(`{"bizInfo":{"pkgId":"1"}}`))
	if v := c.BroadcastConfig(); !v.Enabled || !v.Attachments || v.MaxRecipients != 12 || v.PerDay != 4 || v.PerWeek != 19 || v.PerMonth != 60 || v.DelayMS != 15 {
		t.Fatalf("package 1 %+v", v)
	}
	c.setBroadcastProfile([]byte(`{"bizInfo":{"pkgId":2}}`))
	if v := c.BroadcastConfig(); !v.Enabled || v.Attachments || v.MaxRecipients != 5 {
		t.Fatalf("package 2 leaked previous flags: %+v", v)
	}
	c.setBroadcastProfile([]byte(`{}`))
	if c.BroadcastConfig().Enabled {
		t.Fatal("account without a package kept previous entitlements")
	}
}

func TestBroadcastLabelConfigDoesNotExposeMutableServerSettings(t *testing.T) {
	var wire map[string]any
	if err := json.Unmarshal([]byte(`{
		"setttings":{"features":{"broadcast":{"isEnable":true,"broadcastAllLabels":0,"broadcastTag":["khachhang",123]}}},
		"settings":{"features":{"ba_config":{"ba_pkg_config":{"broadcast_msg":{"enable":{"0":1}}}}}}
	}`), &wire); err != nil {
		t.Fatal(err)
	}
	c := &Client{}
	c.ingestServerInfoConfig(wire)
	got := c.BroadcastConfig()
	if !got.LabelsEnabled || !got.Enabled || got.AllLabels || len(got.LabelTags) != 1 || got.LabelTags[0] != "khachhang" {
		t.Fatalf("unexpected label settings: %+v", got)
	}
	got.LabelTags[0] = "edited"
	if c.BroadcastConfig().LabelTags[0] != "khachhang" {
		t.Fatal("returned writable client state")
	}
}
