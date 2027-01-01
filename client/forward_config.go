package client

// ForwardConfig is a value copy of the PC sharing preferences. A missing
// server field keeps its previous value across partial login responses.
type ForwardConfig struct {
	MaxRecipients    int  `json:"max_recipients,omitempty"`
	MaxMessageBytes  int  `json:"max_message_bytes,omitempty"`
	PrioritizeSelf   bool `json:"prioritize_self,omitempty"`
	ExcludeStrangers bool `json:"exclude_strangers,omitempty"`
}

func (v ForwardConfig) normalized() ForwardConfig {
	if v.MaxRecipients < 1 || v.MaxRecipients > 10000 {
		v.MaxRecipients = 100
	}
	if v.MaxMessageBytes < 4 || v.MaxMessageBytes > 1<<20 {
		v.MaxMessageBytes = 3000
	}
	return v
}

// ForwardConfig exposes the recipient and text limits, not the raw server response.
func (c *Client) ForwardConfig() ForwardConfig {
	if c == nil {
		return ForwardConfig{}.normalized()
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.session.Forward.normalized()
}

func (c *Client) ingestForwardConfig(config map[string]any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v := c.session.Forward
	// PC uses the three-t spelling. Older server responses can use two.
	for _, key := range []string{"settings", "setttings"} {
		settings, _ := config[key].(map[string]any)
		features, _ := settings["features"].(map[string]any)
		if n, ok := serverConfigInt(features["forward_conv_limit"], 1, 10000); ok {
			v.MaxRecipients = n
		}
		if n, ok := serverConfigInt(features["limit_msg_byte"], 4, 1<<20); ok {
			v.MaxMessageBytes = n
		}
		if b, ok := parseServerConfigBool(features["prioritize_share_send2me"]); ok {
			v.PrioritizeSelf = b
		}
		forward, _ := features["forward_messages"].(map[string]any)
		if b, ok := parseServerConfigBool(forward["enable_forward_stranger"]); ok {
			v.ExcludeStrangers = !b
		}
	}
	c.session.Forward = v
}
