package model

import (
	"bytes"
	"encoding/json"
	"time"
)

type ReactionIcon string

const (
	ReactHeart ReactionIcon = "/-heart"
	ReactLike  ReactionIcon = "/-strong"
	ReactHaha  ReactionIcon = ":>"
	ReactWow   ReactionIcon = ":o"
	ReactCry   ReactionIcon = ":-(("
	ReactAngry ReactionIcon = ":-h"
	ReactClear ReactionIcon = ""
)

type Urgency int

const (
	UrgencyNormal    Urgency = 0
	UrgencyImportant Urgency = 1
	UrgencyUrgent    Urgency = 2
)

type MsgType string

const (
	MsgTypeText     MsgType = "webchat"
	MsgTypePhoto    MsgType = "chat.photo"
	MsgTypeSticker  MsgType = "chat.sticker"
	MsgTypeGIF      MsgType = "chat.gif"
	MsgTypeVoice    MsgType = "chat.voice"
	MsgTypeVideo    MsgType = "chat.video.msg"
	MsgTypeFile     MsgType = "share.file"
	MsgTypeLink     MsgType = "share.link"
	MsgTypeContact  MsgType = "chat.recommended"
	MsgTypeUndo     MsgType = "chat.undo"
	MsgTypeLocation MsgType = "chat.location.new"
	MsgTypeDoodle   MsgType = "chat.doodle"
	MsgTypeOA       MsgType = "chat.list.action"
)

type StyleSpan struct {
	Start int    `json:"start"`
	Len   int    `json:"len"`
	Style string `json:"st"`
}

type Mention struct {
	UID    ID  `json:"uid"`
	Offset int `json:"pos"`
	Length int `json:"len"`
	Type   int `json:"type"`
}

type QuoteRef struct {
	OwnerUID   ID     `json:"owner_uid"`
	MsgID      ID     `json:"msg_id"`
	CliMsgID   string `json:"cli_msg_id"`
	CliMsgType int    `json:"cli_msg_type"`
	Timestamp  int64  `json:"ts"`
	TTL        int64  `json:"ttl,omitempty"`
	Text       string `json:"text"`
	AttachJSON string `json:"attach,omitempty"`
}

func (t MsgType) CliMsgType() int {
	switch t {
	case MsgTypeText:
		return 1
	case MsgTypePhoto:
		return 2
	case MsgTypeVoice:
		return 3
	case MsgTypeSticker:
		return 4
	case MsgTypeVideo:
		return 5
	case MsgTypeLocation:
		return 6
	case MsgTypeGIF:
		return 7
	case MsgTypeContact:
		return 17
	case MsgTypeFile:
		return 19
	default:
		return 1
	}
}

// ReactionMsgType returns the upstream Zalo PC MSG_* wire enum used in
// reaction rMsg[].msgType payloads (compact-app-pc.pretty.js:71097-71149, 72584-72601).
func (t MsgType) ReactionMsgType() int {
	switch t {
	case MsgTypeText:
		return 1
	case MsgTypePhoto:
		return 2
	case MsgTypeVoice:
		return 3
	case MsgTypeSticker:
		return 4
	case MsgTypeDoodle:
		return 5
	case MsgTypeContact:
		return 6
	case MsgTypeGIF:
		return 7
	case MsgTypeLocation:
		return 17
	case MsgTypeVideo:
		return 18
	case MsgTypeFile:
		return 19
	case MsgTypeUndo:
		return 20
	case MsgTypeOA:
		return 21
	default:
		return 1
	}
}

// PCCliMsgType returns the upstream Zalo PC CLI_MSG_TYPE_* wire enum
// (compact-app-pc.pretty.js:71490-71531, 72728-72741).
func (t MsgType) PCCliMsgType() int {
	switch t {
	case MsgTypeText:
		return 1
	case MsgTypeVoice:
		return 31
	case MsgTypePhoto:
		return 32
	case MsgTypeSticker:
		return 36
	case MsgTypeDoodle:
		return 37
	case MsgTypeContact:
		return 38
	case MsgTypeLink:
		return 40
	case MsgTypeLocation:
		return 43
	case MsgTypeVideo:
		return 44
	case MsgTypeUndo:
		return 45
	case MsgTypeFile:
		return 46
	case MsgTypeGIF:
		return 49
	case MsgType("chat.zinstant"), MsgType("chat.webcontent"):
		return 52
	case MsgType("chat.zinstant.v2"), MsgType("chat.webcontent.v2"):
		return 61
	default:
		return 1
	}
}

type LinkCard struct {
	URL         string          `json:"href"`
	Title       string          `json:"title"`
	Description string          `json:"desc"`
	ThumbURL    string          `json:"thumb"`
	Src         string          `json:"src,omitempty"`
	Media       json.RawMessage `json:"media,omitempty"`
	MediaJSON   string          `json:"params,omitempty"`
	Raw         json.RawMessage `json:"raw,omitempty"`
}

func (l *LinkCard) UnmarshalJSON(data []byte) error {
	var raw struct {
		Href        string          `json:"href"`
		URL         string          `json:"url"`
		Title       string          `json:"title"`
		Desc        string          `json:"desc"`
		Description string          `json:"description"`
		Thumb       string          `json:"thumb"`
		ThumbURL    string          `json:"thumbUrl"`
		Src         string          `json:"src"`
		Media       json.RawMessage `json:"media"`
		Params      json.RawMessage `json:"params"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*l = LinkCard{
		URL:         firstNonEmptyStr(raw.Href, raw.URL),
		Title:       raw.Title,
		Description: firstNonEmptyStr(raw.Desc, raw.Description),
		ThumbURL:    firstNonEmptyStr(raw.Thumb, raw.ThumbURL),
		Src:         raw.Src,
	}
	mediaTrim := bytes.TrimSpace(raw.Media)
	if len(mediaTrim) > 0 && !bytes.Equal(mediaTrim, []byte("null")) {
		l.Media = append(json.RawMessage(nil), mediaTrim...)
	}
	paramsTrim := bytes.TrimSpace(raw.Params)
	if len(paramsTrim) > 0 && !bytes.Equal(paramsTrim, []byte("null")) {
		var s string
		if json.Unmarshal(paramsTrim, &s) == nil {
			l.MediaJSON = s
		} else {
			l.MediaJSON = string(paramsTrim)
		}
		if len(l.Media) == 0 && (paramsTrim[0] == '{' || paramsTrim[0] == '[') {
			l.Media = append(json.RawMessage(nil), paramsTrim...)
		}
	}
	if l.MediaJSON == "" && len(l.Media) > 0 {
		var s string
		if json.Unmarshal(l.Media, &s) == nil {
			l.MediaJSON = s
		} else {
			l.MediaJSON = string(l.Media)
		}
	}
	return nil
}

type Attachment struct {
	Title       string          `json:"title,omitempty"`
	Description string          `json:"description,omitempty"`
	Href        string          `json:"href,omitempty"`
	Thumb       string          `json:"thumb,omitempty"`
	Params      string          `json:"params,omitempty"`
	Type        string          `json:"type,omitempty"`
	Action      string          `json:"action,omitempty"`
	Raw         json.RawMessage `json:"raw,omitempty"`
}

type Message struct {
	ActionID    ID              `json:"actionId,omitempty"`
	MsgID       ID              `json:"msgId"`
	GlobalMsgID ID              `json:"globalMsgId,omitempty"`
	CliMsgID    string          `json:"cliMsgId"`
	MsgType     MsgType         `json:"msgType"`
	UIDFrom     ID              `json:"uidFrom"`
	IDTo        ID              `json:"idTo"`
	SenderName  string          `json:"dName,omitempty"`
	Content     string          `json:"-"`
	RawContent  json.RawMessage `json:"content,omitempty"`
	Attachment  *Attachment     `json:"-"`
	Link        *LinkCard       `json:"-"`
	Quote       *QuoteData      `json:"quote,omitempty"`
	Mentions    []Mention       `json:"mentions,omitempty"`
	Status      int             `json:"status,omitempty"`
	TimestampMS int64           `json:"-"`
	Timestamp   time.Time       `json:"-"`
	TTL         int64           `json:"ttl,omitempty"`
	IsGroup     bool            `json:"-"`
	IsE2EE      bool            `json:"-"`
	SkipUnread  bool            `json:"-"` // paramsExt.countUnread explicitly set to zero
	Raw         json.RawMessage `json:"-"`
}

type QuoteData struct {
	OwnerID     ID     `json:"ownerId"`
	CliMsgID    ID     `json:"cliMsgId"`
	GlobalMsgID ID     `json:"globalMsgId"`
	CliMsgType  int    `json:"cliMsgType"`
	TS          int64  `json:"ts"`
	Msg         string `json:"msg"`
	Attach      string `json:"attach,omitempty"`
	FromD       string `json:"fromD,omitempty"`
}

func (m Message) QuoteRef() QuoteRef {
	if m.Quote != nil && !m.Quote.GlobalMsgID.IsEmpty() {
		qType := m.Quote.CliMsgType
		if qType == 0 {
			qType = 1
		}
		return QuoteRef{
			OwnerUID:   m.Quote.OwnerID,
			MsgID:      m.Quote.GlobalMsgID,
			CliMsgID:   m.Quote.CliMsgID.String(),
			CliMsgType: qType,
			Timestamp:  m.Quote.TS,
			TTL:        m.TTL,
			Text:       m.Quote.Msg,
			AttachJSON: m.Quote.Attach,
		}
	}
	ts := m.TimestampMS
	if ts == 0 && !m.Timestamp.IsZero() {
		ts = m.Timestamp.UnixMilli()
	}
	return QuoteRef{
		OwnerUID:   m.UIDFrom,
		MsgID:      m.MsgID,
		CliMsgID:   m.CliMsgID,
		CliMsgType: m.MsgType.CliMsgType(),
		Timestamp:  ts,
		TTL:        m.TTL,
		Text:       m.Content,
	}
}

type SendResult struct {
	ClientID string          `json:"client_id"`
	MsgID    ID              `json:"msg_id"`
	Raw      json.RawMessage `json:"raw,omitempty"`
}

type UploadedPhoto struct {
	NormalURL string          `json:"normalUrl"`
	HDURL     string          `json:"hdUrl"`
	ThumbURL  string          `json:"thumbUrl"`
	OriURL    string          `json:"oriUrl"`
	PhotoID   ID              `json:"photoId"`
	ClientID  ID              `json:"clientFileId"`
	Width     int             `json:"width"`
	Height    int             `json:"height"`
	Finished  int             `json:"finished"`
	Raw       json.RawMessage `json:"raw,omitempty"`
}

type MediaItem struct {
	MsgID     ID              `json:"msgId"`
	SenderID  ID              `json:"senderId"`
	MediaType int             `json:"mediaType"`
	URL       string          `json:"url"`
	ThumbURL  string          `json:"thumbUrl"`
	Title     string          `json:"title"`
	Timestamp int64           `json:"ts"`
	Raw       json.RawMessage `json:"raw,omitempty"`
}

type URLSafety struct {
	URL    string          `json:"url"`
	Status int             `json:"status"`
	IsSafe bool            `json:"isSafe"`
	Raw    json.RawMessage `json:"raw,omitempty"`
}

// UnmarshalJSON accepts both upstream camelCase ("isSafe", returned by
// POST /api/message/scanurl cmd 12400) and snake_case ("is_safe"), with
// bool/int/string coercion.
func (u *URLSafety) UnmarshalJSON(data []byte) error {
	var raw struct {
		URL         string          `json:"url"`
		Status      json.RawMessage `json:"status"`
		IsSafeCamel json.RawMessage `json:"isSafe"`
		IsSafeSnake json.RawMessage `json:"is_safe"`
		Raw         json.RawMessage `json:"raw"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*u = URLSafety{
		URL:    raw.URL,
		Status: parseModelInt(raw.Status),
		Raw:    raw.Raw,
	}
	if safe, ok := parseModelBoolOK(raw.IsSafeCamel); ok {
		u.IsSafe = safe
	} else if safe, ok := parseModelBoolOK(raw.IsSafeSnake); ok {
		u.IsSafe = safe
	}
	return nil
}

type MsgStatus struct {
	MsgID ID              `json:"msgId"`
	Raw   json.RawMessage `json:"raw,omitempty"`
}
