package event

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/kami2k1/zalo-api/model"
)

type Message struct {
	model.Message
	IsSelf bool
	// Offline is assigned from the receiving socket frame before dispatch.
	// Other workers may already be processing a later live push.
	Offline bool `json:"-"`
}

type GroupMessage struct {
	model.Message
	GroupID model.ID
	IsSelf  bool
	Offline bool `json:"-"`
}

type Undo struct {
	MsgID       model.ID        `json:"msgId"`
	CliMsgID    string          `json:"cliMsgId"`
	GlobalMsgID model.ID        `json:"globalMsgId"`
	UIDFrom     model.ID        `json:"uidFrom"`
	IDTo        model.ID        `json:"idTo"`
	GroupID     model.ID        `json:"groupId,omitempty"`
	IsGroup     bool            `json:"isGroup"`
	IsSelf      bool            `json:"isSelf"`
	Timestamp   time.Time       `json:"timestamp"`
	Raw         json.RawMessage `json:"raw,omitempty"`
}

type Reaction struct {
	ActionID      model.ID           `json:"actionId,omitempty"`
	MsgID         model.ID           `json:"msgId"`
	CliMsgID      string             `json:"cliMsgId"`
	ReactMsgID    model.ID           `json:"reactMsgId,omitempty"`
	ReactClientID string             `json:"reactClientId,omitempty"`
	SenderID      model.ID           `json:"uidFrom"`
	TargetID      model.ID           `json:"idTo"`
	GroupID       model.ID           `json:"groupId,omitempty"`
	IsGroup       bool               `json:"isGroup"`
	IsSelf        bool               `json:"isSelf"`
	Icon          model.ReactionIcon `json:"rIcon"`
	RType         int                `json:"rType"`
	Timestamp     time.Time          `json:"timestamp"`
	Raw           json.RawMessage    `json:"raw,omitempty"`
}

type Typing struct {
	UID       model.ID        `json:"uid"`
	GroupID   model.ID        `json:"gid,omitempty"`
	IsGroup   bool            `json:"isGroup"`
	IsPC      bool            `json:"isPC"`
	Action    string          `json:"act"`
	Timestamp time.Time       `json:"timestamp"`
	Raw       json.RawMessage `json:"raw,omitempty"`
}

type Delivered struct {
	MsgID         model.ID        `json:"msgId"`
	GlobalOnly    bool            `json:"globalOnly,omitempty"` // MsgID came from globalMsgId/realMsgId, not a conversation cursor.
	CliMsgID      string          `json:"cliMsgId,omitempty"`
	ConvID        model.ID        `json:"convId"`
	IsGroup       bool            `json:"isGroup"`
	DeliveredUIDs []model.ID      `json:"deliveredUids"`
	Timestamp     int64           `json:"ts,omitempty"`
	Raw           json.RawMessage `json:"raw,omitempty"`
}

type Seen struct {
	MsgID      model.ID        `json:"msgId"`
	GlobalOnly bool            `json:"globalOnly,omitempty"` // Same ID space as Delivered.GlobalOnly.
	CliMsgID   string          `json:"cliMsgId,omitempty"`
	ConvID     model.ID        `json:"convId"`
	IsGroup    bool            `json:"isGroup"`
	SeenUIDs   []model.ID      `json:"seenUids"`
	Timestamp  int64           `json:"ts,omitempty"`
	Raw        json.RawMessage `json:"raw,omitempty"`
}

type ClearUnread struct {
	LastMsgID model.ID        `json:"lastMsgId,omitempty"`
	Subchat   bool            `json:"subchat,omitempty"`
	ConvID    model.ID        `json:"convId"`
	IsGroup   bool            `json:"isGroup"`
	Raw       json.RawMessage `json:"raw,omitempty"`
}

// HasMessageCursor separates a wire notification from evidence that the
// other device actually read this conversation through a particular message.
func (e ClearUnread) HasMessageCursor() bool {
	return !e.Subchat && validReadCursor(e.LastMsgID)
}

func validReadCursor(id model.ID) bool {
	s := id.String()
	return len(s) <= 128 && strings.Trim(s, "0") != "" && strings.Trim(s, "0123456789") == ""
}

// ReactionRead is a separate cursor namespace from ordinary messages.
// Control command 613 and clearUnreadsReact must never clear message badges.
type ReactionRead struct {
	ConvID         model.ID
	IsGroup        bool
	LastReactionID model.ID
}

func DecodeReactionRead(raw json.RawMessage) (ReactionRead, bool) {
	var v struct {
		To      model.ID `json:"idTo"`
		IsGroup model.ID `json:"isGroup"`
		Last    model.ID `json:"lastMsgId"`
		Type    model.ID `json:"type"`
	}
	if json.Unmarshal(raw, &v) != nil || v.Type != "1" || !validReadCursor(v.Last) || !validReadCursor(model.ID(v.To.StripGroupPrefix())) {
		return ReactionRead{}, false
	}
	group := strings.HasPrefix(v.To.String(), "g")
	switch v.IsGroup {
	case "true", "1":
		group = true
	case "false", "0":
		if group {
			return ReactionRead{}, false
		}
	case "":
		if !group {
			return ReactionRead{}, false
		}
	default:
		return ReactionRead{}, false
	}
	return ReactionRead{ConvID: v.To, IsGroup: group, LastReactionID: v.Last}, true
}
