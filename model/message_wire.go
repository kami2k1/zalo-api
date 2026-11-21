package model

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

func (m *Message) UnmarshalJSON(data []byte) error {
	type wireMessage struct {
		ActionID    ID              `json:"actionId,omitempty"`
		MsgID       ID              `json:"msgId"`
		CliMsgID    ID              `json:"cliMsgId"`
		MsgType     MsgType         `json:"msgType"`
		UIDFrom     ID              `json:"uidFrom"`
		IDTo        ID              `json:"idTo"`
		SenderName  string          `json:"dName,omitempty"`
		Content     json.RawMessage `json:"content"`
		Quote       json.RawMessage `json:"quote,omitempty"`
		Mentions    json.RawMessage `json:"mentions,omitempty"`
		Status      int             `json:"status,omitempty"`
		TimestampMS json.RawMessage `json:"ts"`
		TTL         int64           `json:"ttl,omitempty"`
		IsGroup     bool            `json:"isGroup,omitempty"`
		IsE2EE      bool            `json:"isE2EE,omitempty"`
	}
	var wire wireMessage
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	*m = Message{
		ActionID:   wire.ActionID,
		MsgID:      wire.MsgID,
		CliMsgID:   wire.CliMsgID.String(),
		MsgType:    wire.MsgType,
		UIDFrom:    wire.UIDFrom,
		IDTo:       wire.IDTo,
		SenderName: wire.SenderName,
		RawContent: append(json.RawMessage(nil), wire.Content...),
		Quote:      parseQuoteData(wire.Quote),
		Mentions:   parseMentions(wire.Mentions),
		Status:     wire.Status,
		TTL:        wire.TTL,
		IsGroup:    wire.IsGroup,
		IsE2EE:     wire.IsE2EE,
		Raw:        append(json.RawMessage(nil), data...),
	}
	m.TimestampMS = parseTimestamp(wire.TimestampMS)
	m.Timestamp = time.UnixMilli(m.TimestampMS)
	var content any
	if len(wire.Content) > 0 && json.Unmarshal(wire.Content, &content) == nil {
		switch value := content.(type) {
		case string:
			m.Content = value
		case map[string]any:
			m.Attachment = decodeAttachment(value)
			m.Content = firstString(value, "title", "description", "text", "href")
			if value["href"] != nil || value["url"] != nil {
				m.Link = &LinkCard{
					URL:         firstString(value, "href", "url"),
					Title:       firstString(value, "title"),
					Description: firstString(value, "description", "desc"),
					ThumbURL:    firstString(value, "thumb", "thumbUrl"),
					Src:         firstString(value, "src"),
					MediaJSON:   firstString(value, "params"),
				}
			}
		default:
			m.Content = string(wire.Content)
		}
	}
	return nil
}

func parseTimestamp(raw json.RawMessage) int64 {
	if len(raw) == 0 {
		return 0
	}
	var number int64
	if json.Unmarshal(raw, &number) == nil {
		return number
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		number, _ = strconv.ParseInt(text, 10, 64)
	}
	return number
}

func parseQuoteData(raw json.RawMessage) *QuoteData {
	if len(raw) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		raw = json.RawMessage(text)
	}
	var wire struct {
		OwnerID     ID              `json:"ownerId"`
		CliMsgID    ID              `json:"cliMsgId"`
		GlobalMsgID ID              `json:"globalMsgId"`
		CliMsgType  int             `json:"cliMsgType"`
		TS          json.RawMessage `json:"ts"`
		Msg         string          `json:"msg"`
		Attach      json.RawMessage `json:"attach,omitempty"`
		FromD       string          `json:"fromD,omitempty"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		return nil
	}
	if wire.OwnerID.IsEmpty() && wire.GlobalMsgID.IsEmpty() && wire.CliMsgID.IsEmpty() {
		return nil
	}
	var attach string
	if len(wire.Attach) > 0 {
		if json.Unmarshal(wire.Attach, &attach) != nil {
			attach = string(wire.Attach)
		}
	}
	return &QuoteData{
		OwnerID:     wire.OwnerID,
		CliMsgID:    wire.CliMsgID,
		GlobalMsgID: wire.GlobalMsgID,
		CliMsgType:  wire.CliMsgType,
		TS:          parseTimestamp(wire.TS),
		Msg:         wire.Msg,
		Attach:      attach,
		FromD:       wire.FromD,
	}
}

func parseMentions(raw json.RawMessage) []Mention {
	if len(raw) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		raw = json.RawMessage(text)
	}
	var list []Mention
	if json.Unmarshal(raw, &list) == nil {
		return list
	}
	return nil
}

func decodeAttachment(value map[string]any) *Attachment {
	if value == nil {
		return nil
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	attachment := &Attachment{
		Title:       firstString(value, "title"),
		Description: firstString(value, "description", "desc"),
		Href:        firstString(value, "href", "url"),
		Thumb:       firstString(value, "thumb", "thumbUrl"),
		Params:      firstString(value, "params"),
		Type:        firstString(value, "type"),
		Action:      firstString(value, "action"),
		Raw:         append(json.RawMessage(nil), encoded...),
	}
	return attachment
}

func firstString(value map[string]any, keys ...string) string {
	for _, key := range keys {
		if item, ok := value[key].(string); ok && item != "" {
			return item
		}
	}
	return ""
}

func (id ID) MarshalText() ([]byte, error) {
	return []byte(id), nil
}

func (id *ID) UnmarshalText(text []byte) error {
	if id == nil {
		return fmt.Errorf("model: cannot unmarshal ID into nil pointer")
	}
	*id = ID(bytes.Clone(text))
	return nil
}
