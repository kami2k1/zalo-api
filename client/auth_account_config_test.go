package client

import (
	"reflect"
	"testing"
)

func TestResetSessionRemovesAccountControlsButKeepsDevice(t *testing.T) {
	c, err := NewClient(Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.mu.Lock()
	c.session.SelfID = "123"
	c.session.RawUIN = "901"
	c.session.IMEI = "test-device"
	c.session.Language = "vi"
	c.session.Send2MeID = "456"
	c.session.MyDocumentNewIcon = true
	c.session.MyDocumentNewIconSet = true
	c.session.Send2MeName = map[string]string{"vi": "test cloud"}
	c.session.Send2MeLegacyName = map[string]string{"vi": "test name"}
	c.session.PhoneSync = &PhoneSyncConfig{V2Enabled: true}
	c.session.ChatDisplay = ChatDisplayConfig{SuggestedStickers: 1, RecentSearchSync: true, OnlyAdminChatDisabled: true, GroupTopicsEnabled: true}
	c.session.Forward = ForwardConfig{MaxRecipients: 3}
	c.session.MediaStore = MediaStoreConfig{GroupMediaCloud: true}
	c.session.ImageLoad = ImageLoadConfig{Configured: true, MaxRetries: 2}
	c.session.Receipts = ReceiptConfig{UseV1: true, GrayOtherDot: true, TabSeenByTime: true}
	c.broadcast = broadcastSettings{pkg: "99", packages: map[string]BroadcastConfig{"99": {Enabled: true, MaxRecipients: 999}}}
	c.mu.Unlock()
	c.Auth.resetSession()
	c.ingestServerInfoConfig(map[string]any{"settings": map[string]any{"features": map[string]any{}}})
	c.mu.RLock()
	s := c.session
	c.mu.RUnlock()
	if s.SelfID != "" || s.RawUIN != "" || s.Send2MeID != "" || s.MyDocumentNewIcon || s.MyDocumentNewIconSet ||
		s.Send2MeName != nil || s.Send2MeLegacyName != nil || s.PhoneSync != nil || s.Forward != (ForwardConfig{}) ||
		c.ChatDisplayConfig() != defaultChatDisplayConfig() || c.MediaStoreConfig() != (MediaStoreConfig{}) ||
		c.ImageLoadConfig() != defaultImageLoadConfig() ||
		c.ReceiptConfig() != (ReceiptConfig{}) || !reflect.DeepEqual(c.BroadcastConfig(), defaultBroadcastConfig()) {
		t.Fatal("previous account controls survived partial login configuration")
	}
	if s.IMEI != "test-device" || s.Language != "vi" {
		t.Fatal("lost device identity or locale")
	}
}
