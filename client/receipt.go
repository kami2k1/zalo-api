package client

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/kami2k1/zalo-api/model"
)

// ReceiptConfig follows ack_seen. The zero value is the PC default
// (v2_enable=true, v1_retry=false), including for older saved sessions.
type ReceiptConfig struct {
	GrayOtherDot  bool             `json:"gray_other_dot,omitempty"`
	TabSeenByTime bool             `json:"tab_seen_by_time,omitempty"`
	UseV1         bool             `json:"use_v1,omitempty"`
	RetryV1       bool             `json:"retry_v1,omitempty"`
	SeenRetry     *SeenRetryConfig `json:"seen_retry,omitempty"`
}

func (c *Client) ReceiptConfig() ReceiptConfig {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.session.Receipts.clone()
}

func (c *Client) ingestReceiptConfig(config map[string]any) {
	for _, name := range []string{"setttings", "settings"} {
		settings, _ := config[name].(map[string]any)
		features, _ := settings["features"].(map[string]any)
		if features == nil {
			continue
		}
		if raw, ok := features["retry_send_seen"].(map[string]any); ok {
			c.mu.Lock()
			c.session.Receipts.ingestSeenRetry(raw)
			c.mu.Unlock()
		}
		count, _ := features["conv_unread_count"].(map[string]any)
		if flag, ok := serverConfigInt(count["apply_gray_dot_others_tab"], 0, 1); ok {
			c.mu.Lock()
			c.session.Receipts.GrayOtherDot = flag == 1
			c.mu.Unlock()
		}
		subtab, _ := features["unread_sub_chat_tab"].(map[string]any)
		if mask, ok := serverConfigInt(subtab["enable_seen_by_ts"], 0, 1<<31-1); ok {
			c.mu.Lock()
			c.session.Receipts.TabSeenByTime = mask&1 != 0
			c.mu.Unlock()
		}
		ack, _ := features["ack_seen"].(map[string]any)
		if ack != nil {
			c.mu.Lock()
			if enabled, ok := parseServerConfigBool(ack["v2_enable"]); ok {
				c.session.Receipts.UseV1 = !enabled
			}
			if retry, ok := parseServerConfigBool(ack["v1_retry"]); ok {
				c.session.Receipts.RetryV1 = retry
			}
			c.mu.Unlock()
		}
		return
	}
}

// V1 takes an array of JSON integers, not a stringified V2 msgInfos.
// Read identifiers as decimal text throughout, even when above 2^53.
func legacyReceiptPayload(req ReceiptReq, group, seen bool) (map[string]any, error) {
	raw, err := normalizeReceiptMsgInfos(req.MsgInfos)
	if err != nil {
		return nil, err
	}
	var info struct {
		Data []struct {
			ID model.ID `json:"gmi"`
		} `json:"data"`
		IDs    []model.ID `json:"msg_ids"`
		Group  model.ID   `json:"grid"`
		Sender model.ID   `json:"senderId"`
		Seen   int        `json:"seen"`
	}
	encoded, _ := raw.(string)
	if err := json.Unmarshal([]byte(encoded), &info); err != nil {
		return nil, err
	}
	if len(info.IDs) == 0 {
		for _, entry := range info.Data {
			info.IDs = append(info.IDs, entry.ID)
		}
	}
	if len(info.IDs) == 0 || len(info.IDs) > 50 {
		return nil, errors.New("zalo: expected 1 to 50 receipt IDs")
	}
	number := func(id model.ID) (json.Number, error) {
		value := strings.TrimLeft(id.String(), "0")
		if value == "" || len(value) > 32 || strings.Trim(value, "0123456789") != "" {
			return "", errors.New("zalo: invalid receipt ID")
		}
		return json.Number(value), nil
	}
	ids := make([]json.Number, len(info.IDs))
	for i, id := range info.IDs {
		ids[i], err = number(id)
		if err != nil {
			return nil, err
		}
	}
	out := map[string]any{"msg_ids": ids}
	if group {
		out["grid"], err = number(model.ID(info.Group.StripGroupPrefix()))
	} else if seen {
		out["senderId"], err = number(info.Sender)
	}
	if err != nil {
		return nil, err
	}
	if !seen {
		if info.Seen != 0 && info.Seen != 1 {
			return nil, errors.New("zalo: invalid receipt seen flag")
		}
		out["seen"] = info.Seen
	}
	return out, nil
}
