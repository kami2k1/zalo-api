package event

import (
	"encoding/json"
	"time"

	"github.com/kami2k1/zalo-api/model"
)

type GroupEventType string

const (
	GroupCreated       GroupEventType = "create_group"
	GroupRenamed       GroupEventType = "rename"
	GroupAvatarUpdated GroupEventType = "update_avatar"
	GroupMemberJoined  GroupEventType = "join"
	GroupMemberAdded   GroupEventType = "add_member"
	GroupMemberLeft    GroupEventType = "leave"
	GroupMemberRemoved GroupEventType = "remove_member"
	GroupMemberKicked  GroupEventType = "kick_member"
	GroupMemberBlocked GroupEventType = "block_member"
	GroupAdminAdded    GroupEventType = "add_admin"
	GroupAdminRemoved  GroupEventType = "remove_admin"
	GroupOwnerChanged  GroupEventType = "change_owner"
	GroupSettingUpdate GroupEventType = "update_setting"
	GroupPinUpdated    GroupEventType = "update_pin"
	GroupLinkUpdated   GroupEventType = "update_link"
	GroupDispersed     GroupEventType = "disperse"
	GroupUnknown       GroupEventType = "other"
)

type EventMember struct {
	UID         model.ID `json:"id"`
	DisplayName string   `json:"dName"`
	Avatar      string   `json:"avatar,omitempty"`
}

type GroupControl struct {
	Type      GroupEventType `json:"type"`
	SubType   string         `json:"subType,omitempty"`
	GroupID   model.ID       `json:"groupId"`
	GroupName string         `json:"groupName,omitempty"`
	CreatorID model.ID       `json:"creatorId,omitempty"`
	SourceID  model.ID       `json:"sourceId,omitempty"`
	// Version and GroupSetting belong to this individual control. Raw
	// continues to contain the complete frame for existing consumers.
	Version       model.ID        `json:"version,omitempty"`
	GroupSetting  json.RawMessage `json:"groupSetting,omitempty"`
	UpdateMembers []EventMember   `json:"updateMembers,omitempty"`
	Timestamp     time.Time       `json:"timestamp"`
	Raw           json.RawMessage `json:"raw,omitempty"`
}

type FriendEventType string

const (
	FriendAdded           FriendEventType = "add"
	FriendRemoved         FriendEventType = "remove"
	FriendRequestReceived FriendEventType = "req"
	FriendRequestAccepted FriendEventType = "accept"
	FriendRequestRejected FriendEventType = "reject"
	FriendRequestUndone   FriendEventType = "undo_req"
	FriendBlocked         FriendEventType = "block"
	FriendUnblocked       FriendEventType = "unblock"
	FriendSeenRequest     FriendEventType = "seen_fr_req"
	FriendUnknown         FriendEventType = "other"
)

type FriendControl struct {
	Type      FriendEventType `json:"type"`
	Action    string          `json:"act"`
	UID       model.ID        `json:"uid"`
	Message   string          `json:"message,omitempty"`
	Src       int             `json:"src,omitempty"`
	Timestamp time.Time       `json:"timestamp"`
	Raw       json.RawMessage `json:"raw,omitempty"`
}

type PollUpdate struct {
	Action    string          `json:"act"`
	GroupID   model.ID        `json:"groupId"`
	PollID    int64           `json:"pollId"`
	ActorID   model.ID        `json:"actorId"`
	Timestamp time.Time       `json:"timestamp"`
	Raw       json.RawMessage `json:"raw,omitempty"`
}

type BoardUpdate struct {
	Action    string          `json:"act"`
	GroupID   model.ID        `json:"groupId,omitempty"`
	TopicID   model.ID        `json:"topicId,omitempty"`
	ActorID   model.ID        `json:"actorId,omitempty"`
	Timestamp time.Time       `json:"timestamp"`
	Raw       json.RawMessage `json:"raw,omitempty"`
}

type CallSignal struct {
	Cmd      int             `json:"cmd"`
	SubCmd   int             `json:"subCmd"`
	Action   string          `json:"act,omitempty"`
	ActType  string          `json:"act_type,omitempty"`
	CallID   int64           `json:"callId,omitempty"`
	CallerID model.ID        `json:"callerId,omitempty"`
	CalleeID model.ID        `json:"calleeId,omitempty"`
	GroupID  model.ID        `json:"groupId,omitempty"`
	Data     json.RawMessage `json:"data,omitempty"`
	Raw      json.RawMessage `json:"raw,omitempty"`
}

// ControlEvent carries decoded WebSocket control items (cmd 600..603) such as
// voice2text, translate, mute, conv_settings, my_settings, and transfer/backup controls.
type ControlEvent struct {
	Cmd     uint16          `json:"cmd"`
	SubCmd  uint8           `json:"subCmd"`
	Action  string          `json:"act,omitempty"`
	ActType string          `json:"act_type,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
	Raw     json.RawMessage `json:"raw,omitempty"`
}
