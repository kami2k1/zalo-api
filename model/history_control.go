package model

import (
	"bytes"
	"encoding/json"
)

const MsgTypeDelete MsgType = "chat.delete"

// IsHistoryControl identifies instructions carried in the message stream.
// The chat.delete.everyone placeholder is visible and must not be discarded.
func (t MsgType) IsHistoryControl() bool {
	return t == MsgTypeUndo || t == MsgTypeDelete
}

// DeleteTarget is one element of chat.delete content. Treat the target and
// actor separately from the message that carries the instruction. Keep wire
// numbers lossless even when an older client encodes them as strings.
type DeleteTarget struct {
	UIDFrom     ID `json:"uidFrom"`
	UIDTo       ID `json:"uidTo"`
	GlobalMsgID ID `json:"globalDelMsgId"`
	ClientMsgID ID `json:"clientDelMsgId"`
	Type        ID `json:"type"`
	ActionType  ID `json:"actionType"`
}

// SinglePrivate excludes conversation boundaries (2, 4), deletions for
// everyone and unknown future actions. Validate scope and IDs before use.
func (v DeleteTarget) SinglePrivate() bool {
	return (v.Type == "1" || v.Type == "3") && (v.ActionType == "" || v.ActionType == "0")
}

// DeleteTargets accepts the server's array of individual instructions only.
// No field on the envelope can supply a missing target ID.
func (m *Message) DeleteTargets() []DeleteTarget {
	if m == nil || m.MsgType != MsgTypeDelete || m.IsE2EE {
		return nil
	}
	b := bytes.TrimSpace(m.RawContent)
	if len(b) == 0 || b[0] != '[' {
		return nil
	}
	var out []DeleteTarget
	if json.Unmarshal(b, &out) != nil {
		return nil
	}
	return out
}
