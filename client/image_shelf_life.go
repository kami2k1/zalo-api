package client

// ImageShelfRule describes when a missing network image may be shown as
// expired. The PC only applies it after a load failure. It does not limit
// how long a working remote or explicitly saved copy may be displayed.
type ImageShelfRule struct {
	Days  int  `json:"days"`
	Never bool `json:"never"`
}

// ImageShelfLifeConfig is scoped to the current signed-in account. These
// fields are independent of the recent-upload retry window.
type ImageShelfLifeConfig struct {
	Configured bool           `json:"configured"`
	Direct     ImageShelfRule `json:"direct"`
	Group      ImageShelfRule `json:"group"`
	SendToMe   ImageShelfRule `json:"send_to_me"`
}

const maxShelfDays = 36500

func (s ImageShelfLifeConfig) normalized() ImageShelfLifeConfig {
	if !s.Configured {
		return ImageShelfLifeConfig{Direct: ImageShelfRule{Days: 7}, Group: ImageShelfRule{Days: 7}, SendToMe: ImageShelfRule{Days: 7, Never: true}}
	}
	for _, rule := range []*ImageShelfRule{&s.Direct, &s.Group, &s.SendToMe} {
		if rule.Days < 0 || rule.Days > maxShelfDays {
			rule.Days = 7
		}
	}
	return s
}

// ImageShelfLife returns the per-conversation defaults even when loading
// a saved profile that predates shelf-life settings.
func (c *Client) ImageShelfLife() ImageShelfLifeConfig {
	return c.ImageLoadConfig().ShelfLife.normalized()
}

func (s *ImageShelfLifeConfig) merge(image map[string]any) {
	if len(image) == 0 {
		return
	}
	v := s.normalized()
	for _, item := range []struct {
		name string
		rule *ImageShelfRule
	}{
		{"11", &v.Direct}, {"group", &v.Group}, {"send2me", &v.SendToMe},
	} {
		if days, ok := serverConfigInt(image["min_shelf_life_"+item.name], 0, maxShelfDays); ok {
			item.rule.Days = days
			v.Configured = true
		}
		raw := image["never_expire_"+item.name]
		if b, ok := raw.(bool); ok {
			item.rule.Never = b
			v.Configured = true
		} else if flag, ok := serverConfigInt(raw, 0, 1); ok {
			item.rule.Never = flag == 1
			v.Configured = true
		}
	}
	if v.Configured {
		*s = v
	}
}
