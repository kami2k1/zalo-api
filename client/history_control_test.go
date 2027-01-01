package client

import (
	"context"
	"testing"
	"time"

	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/internal/ws"
)

func TestUndoNeverBorrowsEnvelopeClientID(t *testing.T) {
	c, err := NewClient(Config{HandlerWorkers: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	ch := make(chan event.Undo, 4)
	c.Handle.OnUndo(func(_ context.Context, v event.Undo) { ch <- v })
	c.handlePushPayload(ws.CmdPushOneOne, []byte(`{"msgs":[
 {"msgId":"900","cliMsgId":"700","msgType":"chat.undo","uidFrom":"111","idTo":"222","content":{"globalMsgId":"888"}},
 {"msgId":"901","cliMsgId":"701","msgType":"chat.undo","uidFrom":"111","idTo":"222","content":{"globalMsgId":"0","cliMsgId":555}},
 {"msgId":"902","cliMsgId":"702","msgType":"chat.undo","uidFrom":"111","idTo":"222","content":{}}
 ]}`))
	expected := map[string]string{"900": "", "901": "555", "902": ""}
	for range 3 {
		select {
		case v := <-ch:
			want, ok := expected[v.MsgID.String()]
			if !ok || v.CliMsgID != want {
				t.Errorf("envelope %q target=%q want=%q", v.MsgID, v.CliMsgID, want)
			}
			delete(expected, v.MsgID.String())
		case <-time.After(2 * time.Second):
			t.Fatal("missing undo")
		}
	}
}
