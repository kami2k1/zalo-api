package model

import (
	"encoding/json"
	"testing"
)

func TestHistoryControlKeepsDisplayableDeletionAndArrayScope(t *testing.T) {
	if !MsgTypeUndo.IsHistoryControl() || !MsgTypeDelete.IsHistoryControl() || MsgType("chat.delete.everyone").IsHistoryControl() || MsgTypeText.IsHistoryControl() {
		t.Fatal("control/placeholder distinction")
	}
	m := Message{MsgType: MsgTypeDelete, MsgID: "900", CliMsgID: "700", RawContent: json.RawMessage(`[
 {"uidFrom":"0","uidTo":222,"globalDelMsgId":9007199254740993123,"clientDelMsgId":"66","type":1},
 {"uidFrom":111,"uidTo":"222","globalDelMsgId":"17","type":"3","actionType":"0"},
 {"type":1,"actionType":1},{"type":2},{"type":4},{"type":9},{"type":1,"actionType":9}
 ]`)}
	got := m.DeleteTargets()
	if len(got) != 7 || got[0].GlobalMsgID != "9007199254740993123" || got[0].ClientMsgID != "66" || got[1].ClientMsgID != "" || got[1].UIDFrom != "111" || got[1].UIDTo != "222" {
		t.Fatal("lost or fabricated a target field")
	}
	for i, v := range got {
		if v.SinglePrivate() != (i < 2) {
			t.Errorf("wrong scope for item %d", i)
		}
	}
	for _, bad := range []string{`{}`, `null`, `[{"type":1},`, `"[]"`} {
		m.RawContent = json.RawMessage(bad)
		if len(m.DeleteTargets()) != 0 {
			t.Fatal("malformed deletion accepted")
		}
	}
	m.RawContent = json.RawMessage(`[{"type":1}]`)
	m.IsE2EE = true
	if len(m.DeleteTargets()) != 0 {
		t.Fatal("decoded unavailable content")
	}
	m.IsE2EE = false
	m.MsgType = MsgTypeText
	if len(m.DeleteTargets()) != 0 {
		t.Fatal("ordinary message treated as instruction")
	}
}
