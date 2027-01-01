package client

// MediaStoreConfig mirrors media_settings. With the PC defaults group media
// is local, while Cloud of Me uses the dedicated send-to-me media service.
type MediaStoreConfig struct {
	GroupMediaCloud     bool `json:"media_cloud,omitempty"`
	MyCloudFromMessages bool `json:"my_cloud_from_messages,omitempty"`
}

func (c *Client) MediaStoreConfig() MediaStoreConfig {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.session.MediaStore
}

func (c *Client) ingestMediaStoreConfig(config map[string]any) {
	for _, name := range []string{"setttings", "settings"} {
		settings, _ := config[name].(map[string]any)
		features, _ := settings["features"].(map[string]any)
		media, _ := features["media_settings"].(map[string]any)
		if media == nil {
			continue
		}
		fromMessages, _ := media["load_media_from_cloud_message"].(map[string]any)
		c.mu.Lock()
		if v, ok := parseServerConfigBool(media["media_cloud"]); ok {
			c.session.MediaStore.GroupMediaCloud = v
		}
		if v, ok := parseServerConfigBool(fromMessages["my_cloud"]); ok {
			c.session.MediaStore.MyCloudFromMessages = v
		}
		c.mu.Unlock()
		return
	}
}
