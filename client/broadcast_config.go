package client

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// BroadcastConfig is the effective configuration for the signed-in account.
// The general limits and the per-package feature are independent in Zalo PC.
type BroadcastConfig struct {
	Configured, Enabled, Attachments bool
	LabelsEnabled, AllLabels         bool
	LabelTags                        []string
	MaxRecipients                    int
	PerDay, PerWeek, PerMonth        int
	DelayMS                          int
}

type broadcastSettings struct {
	pkg      string
	defaults BroadcastConfig
	packages map[string]BroadcastConfig
}

func defaultBroadcastConfig() BroadcastConfig {
	return BroadcastConfig{MaxRecipients: 10, PerDay: 3, PerWeek: 15, PerMonth: 50, DelayMS: 10, AllLabels: true}
}

func (c *Client) BroadcastConfig() BroadcastConfig {
	if c == nil {
		return defaultBroadcastConfig()
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	b := c.broadcast
	v := b.defaults
	if v.MaxRecipients <= 0 {
		v = defaultBroadcastConfig()
	}
	if b.packages != nil {
		pkg := b.pkg
		if pkg == "" {
			pkg = "0"
		}
		p := b.packages[pkg]
		v.Configured, v.Enabled = true, p.Enabled
		v.Attachments = p.Enabled && p.Attachments
		if p.MaxRecipients > 0 {
			v.MaxRecipients = p.MaxRecipients
		}
	}
	v.LabelTags = slices.Clone(v.LabelTags)
	return v
}

func (c *Client) setBroadcastProfile(raw json.RawMessage) {
	var me struct {
		BizInfo struct {
			Package json.RawMessage `json:"pkgId"`
		} `json:"bizInfo"`
	}
	if json.Unmarshal(raw, &me) != nil {
		return
	}
	var id json.Number
	if json.Unmarshal(me.BizInfo.Package, &id) != nil || id == "" {
		id = "0"
	}
	c.mu.Lock()
	c.broadcast.pkg = id.String()
	c.mu.Unlock()
}

func (c *Client) ingestBroadcastConfig(config map[string]any) {
	obj := func(x any) map[string]any {
		m, _ := x.(map[string]any)
		return m
	}
	var limits, feature map[string]any
	for _, key := range []string{"setttings", "settings"} {
		features := obj(obj(config[key])["features"])
		if limits == nil {
			limits = obj(features["broadcast"])
		}
		if feature == nil {
			feature = obj(obj(obj(features["ba_config"])["ba_pkg_config"])["broadcast_msg"])
		}
	}
	if limits == nil && feature == nil {
		return
	}
	number := func(raw any, fallback int) int {
		n, err := strconv.Atoi(fmt.Sprint(raw))
		if err != nil || n <= 0 || n > 1_000_000 {
			return fallback
		}
		return n
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if limits != nil {
		d := defaultBroadcastConfig()
		d.LabelsEnabled, _ = parseServerConfigBool(limits["isEnable"])
		if v, ok := parseServerConfigBool(limits["broadcastAllLabels"]); ok {
			d.AllLabels = v
		}
		if tags, ok := limits["broadcastTag"].([]any); ok {
			for _, v := range tags {
				if tag, ok := v.(string); ok && strings.TrimSpace(tag) != "" {
					d.LabelTags = append(d.LabelTags, strings.TrimSpace(tag))
				}
			}
		}
		d.MaxRecipients = number(limits["maxFriend"], d.MaxRecipients)
		d.PerDay = number(limits["maxTimesADay"], d.PerDay)
		d.PerWeek = number(limits["maxTimesAWeek"], d.PerWeek)
		d.PerMonth = number(limits["maxTimesAMonth"], d.PerMonth)
		d.DelayMS = number(limits["delayTime"], d.DelayMS)
		c.broadcast.defaults = d
	}
	if feature != nil {
		cfg := obj(feature["config"])
		counts := obj(cfg["limit_conversations"])
		attachments := obj(cfg["enable_broadcast_msg_file_photo"])
		c.broadcast.packages = make(map[string]BroadcastConfig)
		for id, active := range obj(feature["enable"]) {
			enabled, _ := parseServerConfigBool(active)
			files, _ := parseServerConfigBool(attachments[id])
			c.broadcast.packages[id] = BroadcastConfig{Enabled: enabled, Attachments: files, MaxRecipients: number(counts[id], 0)}
		}
	}
}
