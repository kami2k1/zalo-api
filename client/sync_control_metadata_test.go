package client

import (
	"context"
	"github.com/kami2k1/zalo-api/model"
	"slices"
	"testing"
	"time"

	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/internal/ws"
)

func TestControlTimestampAndScopedClearSurviveDispatch(t *testing.T) {
	c, err := NewClient(Config{HandlerWorkers: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	got := make(chan event.SyncState, 2)
	c.Handle.OnSyncState(func(_ context.Context, v event.SyncState) { got <- v })
	batch := []byte(`{"controls":[{"ts":"1234","content":{"act_type":"transfer_msg","act":"transfer_after_login","data":{}}},{"ts":1240,"content":{"ts":1239,"act_type":"transfer_msg","act":"transfer_after_login","data":{}}}]}`)
	if !c.dispatchControlsPayload(t.Context(), ws.Frame{Cmd: 600}, batch) {
		t.Fatal("no transfer event")
	}
	for _, want := range []int64{1234, 1239} {
		select {
		case v := <-got:
			if v.TimestampMS != want {
				t.Errorf("timestamp=%d want %d", v.TimestampMS, want)
			}
		case <-time.After(time.Second):
			t.Fatal("missing transfer event")
		}
	}
	clear := make(chan event.ClearUnread, 1)
	c.Handle.OnClearUnread(func(_ context.Context, v event.ClearUnread) { clear <- v })
	c.dispatchClearUnread([]byte(`{"idTo":"51","isGroup":1,"type":"2","sct":3,"lastMsgId":"789"}`), false)
	select {
	case v := <-clear:
		if !v.Subchat || v.LastMsgID != "789" || !v.IsGroup {
			t.Fatal("lost clear scope or cursor")
		}
	case <-time.After(time.Second):
		t.Fatal("missing clear event")
	}
}

func TestRestartFirstPullNeverSkipsToAdvertisedHead(t *testing.T) {
	store := newMemoryQueueCursorStore(map[string]QueueCursor{"511_0": {LastActionID: "700", PreIDs: []model.ID{"699"}}})
	c, err := NewClient(Config{HandlerWorkers: 1, QueueCursorStore: store})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	requests := map[uint16]map[string]any{}
	c.sendSocketHook = func(cmd uint16, sub uint8, data any) { requests[cmd] = data.(map[string]any) }
	c.handleSocketFrame(ws.Frame{Cmd: ws.CmdAuthen}, []byte(`{"data":{"qCmds":[{"cmd":511,"subCmd":0,"lastId":"950","preIds":["949"]},{"cmd":510,"subCmd":0,"lastId":"300"}]}}`))
	if requests[511]["lastId"] != model.ID("700") || !slices.Equal(requests[511]["preIds"].([]model.ID), []model.ID{"699"}) || requests[510]["lastId"] != model.ID("1") {
		t.Fatal("server queue head replaced the local delivery boundary")
	}
	events := make(chan event.QueueOverflow, 1)
	c.Handle.OnQueueOverflow(func(_ context.Context, v event.QueueOverflow) { events <- v })
	c.handleSocketFrame(ws.Frame{Cmd: 511}, []byte(`{"queueStatus":{"511_0":{"evict":1,"lastId":"950"}},"lastActionId":"950"}`))
	select {
	case ev := <-events:
		if ev.PreviousLastIDs["511_0"] != "700" {
			t.Fatal("lost pre-overflow cursor")
		}
	case <-time.After(time.Second):
		t.Fatal("no overflow event")
	}
}
