package zalo

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/internal/ws"
)

func TestGroupControlPreservesEachPCActionAndSetting(t *testing.T) {
	c, err := NewClient(Config{HandlerWorkers: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	got := make(chan event.GroupControl, 3)
	c.Handle.OnGroupControl(func(_ context.Context, v event.GroupControl) { got <- v })
	body := []byte(`{"controls":[
		{"ts":900,"content":{"act":"update_setting","act_type":"group","data":{"groupId":91,"type":2,"version":9007199254740993,"time":"701","groupSetting":{"lockSendMsg":1}}}},
		{"ts":901,"content":{"act":"remove_admin","act_type":"group","data":"{\"groupId\":92,\"type\":\"2\",\"updateMembers\":[{\"id\":10}]}"}},
		{"ts":902,"content":{"act":"force","act_type":"update_setting","data":{"groupId":93,"groupSetting":{"lockSendMsg":0}}}}
	]}`)
	if !c.dispatchControlsPayload(t.Context(), ws.Frame{Cmd: 600}, body) {
		t.Fatal("dropped group batch")
	}
	for i, expect := range []event.GroupEventType{event.GroupSettingUpdate, event.GroupAdminRemoved, event.GroupSettingUpdate} {
		select {
		case v := <-got:
			if v.Type != expect || !bytes.Equal(v.Raw, body) || v.Timestamp.UnixMilli() != []int64{701, 901, 902}[i] {
				t.Fatalf("control %d: type=%q time=%v", i, v.Type, v.Timestamp)
			}
			switch i {
			case 0:
				if v.Version != "9007199254740993" || v.GroupID != "91" || string(v.GroupSetting) != `{"lockSendMsg":1}` {
					t.Fatal("missing group role setting")
				}
			case 1:
				if len(v.UpdateMembers) != 1 || v.UpdateMembers[0].UID != "10" || v.GroupID != "92" || v.GroupSetting != nil {
					t.Fatal("mixed controls")
				}
			case 2:
				if v.GroupID != "93" || string(v.GroupSetting) != `{"lockSendMsg":0}` {
					t.Fatal("lost explicit zero")
				}
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("missing group control %d", i)
		}
	}
}
