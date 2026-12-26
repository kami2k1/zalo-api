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
		ActionID       ID              `json:"actionId,omitempty"`
		MsgID          ID              `json:"msgId"`
		GlobalMsgID    ID              `json:"globalMsgId,omitempty"`
		GlobalMsgIDAlt ID              `json:"global_msg_id,omitempty"`
		RealMsgID      ID              `json:"realMsgId,omitempty"`
		CliMsgID       ID              `json:"cliMsgId"`
		MsgType        MsgType         `json:"msgType"`
		UIDFrom        ID              `json:"uidFrom"`
		IDTo           ID              `json:"idTo"`
		SenderName     string          `json:"dName,omitempty"`
		Content        json.RawMessage `json:"content"`
		Quote          json.RawMessage `json:"quote,omitempty"`
		Mentions       json.RawMessage `json:"mentions,omitempty"`
		Status         json.RawMessage `json:"status,omitempty"`
		TimestampMS    json.RawMessage `json:"ts"`
		TTL            json.RawMessage `json:"ttl,omitempty"`
		IsGroup        json.RawMessage `json:"isGroup,omitempty"`
		IsE2EE         json.RawMessage `json:"isE2EE,omitempty"`
		ParamsExt      json.RawMessage `json:"paramsExt,omitempty"`
	}
	var wire wireMessage
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	globalID := wire.GlobalMsgID
	if globalID.IsEmpty() {
		globalID = wire.GlobalMsgIDAlt
	}
	if globalID.IsEmpty() {
		globalID = wire.RealMsgID
	}
	msgID := wire.MsgID
	if msgID.IsEmpty() && !globalID.IsEmpty() {
		msgID = globalID
	}
	if globalID.IsEmpty() {
		globalID = msgID
	}
	*m = Message{
		ActionID:    wire.ActionID,
		MsgID:       msgID,
		GlobalMsgID: globalID,
		CliMsgID:    wire.CliMsgID.String(),
		MsgType:     wire.MsgType,
		UIDFrom:     wire.UIDFrom,
		IDTo:        wire.IDTo,
		SenderName:  wire.SenderName,
		RawContent:  append(json.RawMessage(nil), wire.Content...),
		Quote:       parseQuoteData(wire.Quote),
		Mentions:    parseMentions(wire.Mentions),
		Status:      int(parseTimestamp(wire.Status)),
		TTL:         parseTimestamp(wire.TTL),
		IsGroup:     parseWireBool(wire.IsGroup),
		IsE2EE:      parseWireBool(wire.IsE2EE),
		SkipUnread:  skipUnread(wire.ParamsExt),
		Raw:         append(json.RawMessage(nil), data...),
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
		case []any:
			m.Content, m.Attachment = decodeArrayContent(value, wire.Content)
		default:
			// Preserve raw JSON in m.RawContent without leaking raw JSON into m.Content.
		}
	}
	return nil
}

// The PC client suppresses badges only for an explicit zero. Missing or
// malformed optional metadata must not make an ordinary message disappear.
func skipUnread(raw json.RawMessage) bool {
	if len(raw) == 0 {
		return false
	}
	if raw[0] == '"' {
		var text string
		if json.Unmarshal(raw, &text) != nil {
			return false
		}
		raw = []byte(text)
	}
	var ext struct {
		Count json.RawMessage `json:"countUnread"`
	}
	if json.Unmarshal(raw, &ext) != nil {
		return false
	}
	switch string(bytes.TrimSpace(ext.Count)) {
	case "0", `"0"`, "false":
		return true
	}
	return false
}

func parseTimestamp(raw json.RawMessage) int64 {
	if len(raw) == 0 {
		return 0
	}
	var number int64
	if json.Unmarshal(raw, &number) == nil {
		return number
	}
	var floatVal float64
	if json.Unmarshal(raw, &floatVal) == nil {
		return int64(floatVal)
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		number, _ = strconv.ParseInt(text, 10, 64)
	}
	return number
}

func parseWireBool(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return false
	}
	var b bool
	if json.Unmarshal(trimmed, &b) == nil {
		return b
	}
	var n int64
	if json.Unmarshal(trimmed, &n) == nil {
		return n != 0
	}
	var s string
	if json.Unmarshal(trimmed, &s) == nil {
		return s == "1" || s == "true" || s == "TRUE"
	}
	return false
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

func decodeArrayContent(items []any, raw json.RawMessage) (string, *Attachment) {
	var headerObj map[string]any
	var firstObj map[string]any
	var firstText string
	for _, entry := range items {
		switch el := entry.(type) {
		case map[string]any:
			if firstObj == nil {
				firstObj = el
			}
			text := firstString(el, "title", "description", "desc", "text")
			elType := firstString(el, "type")
			if elType == "l.a.header.full" || elType == "l.a.header.only" {
				if headerObj == nil {
					headerObj = el
				}
				if text != "" {
					att := decodeAttachment(el)
					if att != nil && len(raw) > 0 {
						att.Raw = append(json.RawMessage(nil), raw...)
					}
					return text, att
				}
			}
			if firstText == "" && text != "" {
				firstText = text
				firstObj = el
			}
		case string:
			if firstText == "" && el != "" {
				firstText = el
			}
		}
	}
	chosen := headerObj
	if chosen == nil {
		chosen = firstObj
	}
	var att *Attachment
	if chosen != nil {
		att = decodeAttachment(chosen)
		if att != nil && len(raw) > 0 {
			att.Raw = append(json.RawMessage(nil), raw...)
		}
	}
	return firstText, att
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
