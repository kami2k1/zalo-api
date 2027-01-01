package client

import (
	"encoding/json"
	"testing"
)

func TestForwardConfigAccountDefaultsPartialAndRestore(t *testing.T) {
	c := &Client{}
	defaults := ForwardConfig{MaxRecipients: 100, MaxMessageBytes: 3000}
	if c.ForwardConfig() != defaults || (*Client)(nil).ForwardConfig() != defaults {
		t.Fatal("defaults")
	}
	read := func(raw string) {
		t.Helper()
		var data map[string]any
		if err := json.Unmarshal([]byte(raw), &data); err != nil {
			t.Fatal(err)
		}
		c.ingestServerInfoConfig(data)
	}
	read(`{"settings":{"features":{"forward_conv_limit":30,"limit_msg_byte":"2048"}},"setttings":{"features":{"forward_conv_limit":"12","prioritize_share_send2me":1,"forward_messages":{"enable_forward_stranger":0}}}}`)
	want := ForwardConfig{MaxRecipients: 12, MaxMessageBytes: 2048, PrioritizeSelf: true, ExcludeStrangers: true}
	if got := c.ForwardConfig(); got != want {
		t.Fatalf("decode %+v", got)
	}
	read(`{"setttings":{"features":{"forward_conv_limit":0.5,"limit_msg_byte":-1,"forward_messages":{}}}}`)
	if got := c.ForwardConfig(); got != want {
		t.Fatalf("partial update %+v", got)
	}
	raw, err := json.Marshal(c.session)
	if err != nil {
		t.Fatal(err)
	}
	c = &Client{}
	if err = json.Unmarshal(raw, &c.session); err != nil || c.ForwardConfig() != want {
		t.Fatalf("session %v %+v", err, c.ForwardConfig())
	}
	read(`{"settings":{"features":{"forward_messages":{"enable_forward_stranger":true},"prioritize_share_send2me":false}}}`)
	want.PrioritizeSelf = false
	want.ExcludeStrangers = false
	if got := c.ForwardConfig(); got != want {
		t.Fatalf("disable %+v", got)
	}
}
