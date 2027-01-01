package client

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/internal/ws"
)

func TestMessageOriginFollowsSocketFrame(t *testing.T) {
	c, err := NewClient(Config{HandlerWorkers: 4})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	type received struct {
		id             string
		group, offline bool
	}
	const count = 640
	queue := make(chan received, count)
	c.Handle.OnMessage(func(_ context.Context, m event.Message) {
		queue <- received{m.MsgID.String(), false, m.Offline}
	})
	c.Handle.OnGroupMessage(func(_ context.Context, m event.GroupMessage) {
		queue <- received{m.MsgID.String(), true, m.Offline}
	})
	// A raw handler may be blocked while typed handlers process other frames.
	release := make(chan struct{})
	defer close(release)
	c.Handle.OnRawFrame(func(_ context.Context, f event.RawFrame) {
		if f.Cmd == 510 && f.SubCmd == 1 {
			<-release
		}
	})
	want := make(map[string]received)
	for i := range count {
		cmd := []uint16{510, 521, 711, 501, 511, 710, 513, 514, 515, 713, 715, 551, 552, 534, 570, 521}[i%16]
		group := cmd == 511 || cmd == 711 || cmd == 521 || cmd == 552 || cmd == 514 || cmd == 515 || cmd == 715
		live := cmd == 501 || cmd == 521 || cmd == 551 || cmd == 552 || cmd == 534 || cmd == 570
		id := fmt.Sprint(100000 + i)
		want[id] = received{id, group, !live}
		f := ws.Frame{Cmd: cmd}
		if i == 0 {
			f.SubCmd = 1
		}
		c.handleSocketFrame(f, []byte(fmt.Sprintf(`{"msgs":[{"idTo":"50","uidFrom":"22","msgId":"%s","msgType":"webchat","content":"test","ts":1700000000000}]}`, id)))
	}
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	for len(want) != 0 {
		select {
		case got := <-queue:
			if want[got.id] != got {
				t.Fatalf("wrong frame origin: got %+v want %+v", got, want[got.id])
			}
			delete(want, got.id)
		case <-timer.C:
			t.Fatalf("missing %d typed events", len(want))
		}
	}
}
