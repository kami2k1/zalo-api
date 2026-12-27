package event

import (
	"encoding/json"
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
