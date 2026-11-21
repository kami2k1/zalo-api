package model

import (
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

type LinkCard struct {
	URL         string `json:"href"`
	Title       string `json:"title"`
	Description string `json:"desc"`
	ThumbURL    string `json:"thumb"`
	Src         string `json:"src,omitempty"`
	MediaJSON   string `json:"params,omitempty"`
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
	IsSafe bool            `json:"is_safe"`
	Raw    json.RawMessage `json:"raw,omitempty"`
}

type MsgStatus struct {
	MsgID ID              `json:"msgId"`
	Raw   json.RawMessage `json:"raw,omitempty"`
}
