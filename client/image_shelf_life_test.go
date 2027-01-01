package client

import (
	"encoding/json"
	"testing"
)

func TestImageShelfLifeOverridesAndOldSessions(t *testing.T) {
	defaults := ImageShelfLifeConfig{Direct: ImageShelfRule{Days: 7}, Group: ImageShelfRule{Days: 7}, SendToMe: ImageShelfRule{Days: 7, Never: true}}
	c := &Client{}
	if (*Client)(nil).ImageShelfLife() != defaults || c.ImageShelfLife() != defaults {
		t.Fatal("missing desktop defaults")
	}
	c.session.ImageLoad = ImageLoadConfig{Configured: true, MaxRetries: 4}
	if c.ImageShelfLife() != defaults {
		t.Fatal("legacy retry policy erased shelf-life defaults")
	}
	feed := func(s string) {
		t.Helper()
		var raw map[string]any
		if err := json.Unmarshal([]byte(s), &raw); err != nil {
			t.Fatal(err)
		}
		c.ingestServerInfoConfig(raw)
	}
	feed(`{"settings":{"features":{"image":{"min_shelf_life_group":22,"min_shelf_life_11":"12","never_expire_group":1,"never_expire_11":true}}},"setttings":{"features":{"image":{"min_shelf_life_group":0,"min_shelf_life_send2me":15,"never_expire_send2me":"0"}}}}`)
	want := ImageShelfLifeConfig{Configured: true, Direct: ImageShelfRule{Days: 12, Never: true}, Group: ImageShelfRule{Never: true}, SendToMe: ImageShelfRule{Days: 15}}
	if c.ImageShelfLife() != want || c.ImageLoadConfig().MaxRetries != 4 {
		t.Fatalf("partial merge: %+v", c.ImageLoadConfig())
	}
	feed(`{"settings":{"features":{"file":{"min_shelf_life_11":1},"image":{"never_expire_send2me":-1,"min_shelf_life_11":0.5,"min_shelf_life_group":-1,"min_shelf_life_send2me":1e20,"never_expire_11":"invalid"}}}}`)
	raw, err := json.Marshal(c.session)
	if err != nil {
		t.Fatal(err)
	}
	restored := &Client{}
	if json.Unmarshal(raw, &restored.session) != nil || restored.ImageShelfLife() != want {
		t.Fatal("round trip lost a remote setting or accepted invalid data")
	}
	c.session.ImageLoad = ImageLoadConfig{}
	feed(`{"settings":{"features":{"image":{"min_shelf_life_group":0,"never_expire_send2me":false}}}}`)
	got := c.ImageShelfLife()
	if got.Group.Days != 0 || got.Direct.Days != 7 || got.SendToMe.Never || c.ImageLoadConfig().MaxRetries != 20 {
		t.Fatalf("explicit zero or independent retries lost: %+v", got)
	}
	if restored.ImageShelfLife() != want {
		t.Fatal("changed a separate account")
	}
}
