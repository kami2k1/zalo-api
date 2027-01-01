package client

// ImageLoadConfig holds the per-account limits used while a recently sent
// image is still being prepared by the server. All times are milliseconds.
// Configured distinguishes an explicit zero from sessions saved before
// these fields were available.
type ImageLoadConfig struct {
	ShelfLife          ImageShelfLifeConfig `json:"shelf_life,omitzero"`
	Configured         bool                 `json:"configured"`
	MaxServerProcessMS int                  `json:"max_server_process_time"`
	NotReadyDelayMS    int                  `json:"not_ready_delay"`
	MaxRetries         int                  `json:"maxtry_all"`
}

func defaultImageLoadConfig() ImageLoadConfig {
	return ImageLoadConfig{MaxServerProcessMS: 120000, NotReadyDelayMS: 8000, MaxRetries: 20}
}

func (v ImageLoadConfig) normalized() ImageLoadConfig {
	d := defaultImageLoadConfig()
	if !v.Configured {
		d.ShelfLife = v.ShelfLife
		return d
	}
	if v.MaxServerProcessMS < 0 || v.MaxServerProcessMS > 86400000 {
		v.MaxServerProcessMS = d.MaxServerProcessMS
	}
	if v.NotReadyDelayMS < 0 || v.NotReadyDelayMS > 86400000 {
		v.NotReadyDelayMS = d.NotReadyDelayMS
	}
	if v.MaxRetries < 0 || v.MaxRetries > 1000 {
		v.MaxRetries = d.MaxRetries
	}
	return v
}

// ImageLoadConfig returns the desktop defaults for a client without a
// saved session and a value copy of the current settings otherwise.
func (c *Client) ImageLoadConfig() ImageLoadConfig {
	if c == nil {
		return defaultImageLoadConfig()
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.session.ImageLoad.normalized()
}

func (c *Client) ingestImageLoadConfig(config map[string]any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v := c.session.ImageLoad.normalized()
	for _, name := range []string{"settings", "setttings"} {
		settings, _ := config[name].(map[string]any)
		features, _ := settings["features"].(map[string]any)
		image, _ := features["image"].(map[string]any)
		v.ShelfLife.merge(image)
		for _, field := range []struct {
			key   string
			value *int
			max   int
		}{
			{"max_server_process_time", &v.MaxServerProcessMS, 86400000},
			{"not_ready_delay", &v.NotReadyDelayMS, 86400000},
			{"maxtry_all", &v.MaxRetries, 1000},
		} {
			if n, ok := serverConfigInt(image[field.key], 0, field.max); ok {
				*field.value = n
				v.Configured = true
			}
		}
	}
	if v.Configured || v.ShelfLife.Configured {
		c.session.ImageLoad = v
	}
}
