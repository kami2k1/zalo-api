package client

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/kami2k1/zalo-api/event"
)

var ErrDispatcherClosed = errors.New("zalo: event dispatcher is closed")

type dispatchJob struct {
	ctx context.Context
	fn  func(context.Context, any)
	ev  any
}

type Dispatcher struct {
	mu       sync.RWMutex
	handlers map[string]map[uint64]func(context.Context, any)
	jobs     chan dispatchJob
	ctx      context.Context
	cancel   context.CancelFunc
	closed   bool
	nextID   atomic.Uint64
	workers  sync.WaitGroup
}

func NewDispatcher(workerCount int) *Dispatcher {
	if workerCount < 1 {
		workerCount = 1
	}
	if workerCount > 256 {
		workerCount = 256
	}
	ctx, cancel := context.WithCancel(context.Background())
	d := &Dispatcher{
		handlers: make(map[string]map[uint64]func(context.Context, any)),
		jobs:     make(chan dispatchJob, workerCount*8),
		ctx:      ctx,
		cancel:   cancel,
	}
	for i := 0; i < workerCount; i++ {
		d.workers.Add(1)
		go d.worker()
	}
	return d
}

func (d *Dispatcher) On(fn any) (unsubscribe func()) {
	if d == nil || fn == nil {
		return func() {}
	}
	var key string
	var invoke func(context.Context, any)
	switch handler := fn.(type) {
	case func(context.Context, event.Connected):
		key, invoke = "connected", func(ctx context.Context, ev any) { handler(ctx, ev.(event.Connected)) }
	case func(context.Context, event.Disconnected):
		key, invoke = "disconnected", func(ctx context.Context, ev any) { handler(ctx, ev.(event.Disconnected)) }
	case func(context.Context, error):
		key, invoke = "error", func(ctx context.Context, ev any) { handler(ctx, ev.(error)) }
	case func(context.Context, event.Message):
		key, invoke = "message", func(ctx context.Context, ev any) { handler(ctx, ev.(event.Message)) }
	case func(context.Context, event.GroupMessage):
		key, invoke = "group_message", func(ctx context.Context, ev any) { handler(ctx, ev.(event.GroupMessage)) }
	case func(context.Context, event.Undo):
		key, invoke = "undo", func(ctx context.Context, ev any) { handler(ctx, ev.(event.Undo)) }
	case func(context.Context, event.Reaction):
		key, invoke = "reaction", func(ctx context.Context, ev any) { handler(ctx, ev.(event.Reaction)) }
	case func(context.Context, event.Typing):
		key, invoke = "typing", func(ctx context.Context, ev any) { handler(ctx, ev.(event.Typing)) }
	case func(context.Context, event.Delivered):
		key, invoke = "delivered", func(ctx context.Context, ev any) { handler(ctx, ev.(event.Delivered)) }
	case func(context.Context, event.Seen):
		key, invoke = "seen", func(ctx context.Context, ev any) { handler(ctx, ev.(event.Seen)) }
	case func(context.Context, event.ReactionRead):
		key, invoke = "reaction_read", func(ctx context.Context, ev any) { handler(ctx, ev.(event.ReactionRead)) }
	case func(context.Context, event.ClearUnread):
		key, invoke = "clear_unread", func(ctx context.Context, ev any) { handler(ctx, ev.(event.ClearUnread)) }
	case func(context.Context, event.GroupControl):
		key, invoke = "group_control", func(ctx context.Context, ev any) { handler(ctx, ev.(event.GroupControl)) }
	case func(context.Context, event.PollUpdate):
		key, invoke = "poll_update", func(ctx context.Context, ev any) { handler(ctx, ev.(event.PollUpdate)) }
	case func(context.Context, event.BoardUpdate):
		key, invoke = "board_update", func(ctx context.Context, ev any) { handler(ctx, ev.(event.BoardUpdate)) }
	case func(context.Context, event.FriendControl):
		key, invoke = "friend_control", func(ctx context.Context, ev any) { handler(ctx, ev.(event.FriendControl)) }
	case func(context.Context, event.CallSignal):
		key, invoke = "call_signal", func(ctx context.Context, ev any) { handler(ctx, ev.(event.CallSignal)) }
	case func(context.Context, event.ControlEvent):
		key, invoke = "control_event", func(ctx context.Context, ev any) { handler(ctx, ev.(event.ControlEvent)) }
	case func(context.Context, event.CloudUpdate):
		key, invoke = "cloud_update", func(ctx context.Context, ev any) { handler(ctx, ev.(event.CloudUpdate)) }
	case func(context.Context, event.SyncState):
		key, invoke = "sync_state", func(ctx context.Context, ev any) { handler(ctx, ev.(event.SyncState)) }
	case func(context.Context, event.E2EESignal):
		key, invoke = "e2ee_signal", func(ctx context.Context, ev any) { handler(ctx, ev.(event.E2EESignal)) }
	case func(context.Context, event.RawFrame):
		key, invoke = "raw_frame", func(ctx context.Context, ev any) { handler(ctx, ev.(event.RawFrame)) }
	case func(context.Context, event.QueueOverflow):
		key, invoke = "queue_overflow", func(ctx context.Context, ev any) { handler(ctx, ev.(event.QueueOverflow)) }
	default:
		return func() {}
	}
	id := d.nextID.Add(1)
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return func() {}
	}
	if d.handlers[key] == nil {
		d.handlers[key] = make(map[uint64]func(context.Context, any))
	}
	d.handlers[key][id] = invoke
	d.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			d.mu.Lock()
			delete(d.handlers[key], id)
			d.mu.Unlock()
		})
	}
}

func (d *Dispatcher) OnConnected(fn func(context.Context, event.Connected)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnDisconnected(fn func(context.Context, event.Disconnected)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnError(fn func(context.Context, error)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnMessage(fn func(context.Context, event.Message)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnGroupMessage(fn func(context.Context, event.GroupMessage)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnUndo(fn func(context.Context, event.Undo)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnReaction(fn func(context.Context, event.Reaction)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnTyping(fn func(context.Context, event.Typing)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnDelivered(fn func(context.Context, event.Delivered)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnSeen(fn func(context.Context, event.Seen)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnReactionRead(fn func(context.Context, event.ReactionRead)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnClearUnread(fn func(context.Context, event.ClearUnread)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnGroupControl(fn func(context.Context, event.GroupControl)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnPollUpdate(fn func(context.Context, event.PollUpdate)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnBoardUpdate(fn func(context.Context, event.BoardUpdate)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnFriendControl(fn func(context.Context, event.FriendControl)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnCallSignal(fn func(context.Context, event.CallSignal)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnControlEvent(fn func(context.Context, event.ControlEvent)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnCloudUpdate(fn func(context.Context, event.CloudUpdate)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnSyncState(fn func(context.Context, event.SyncState)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnE2EESignal(fn func(context.Context, event.E2EESignal)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnRawFrame(fn func(context.Context, event.RawFrame)) func() {
	return d.On(fn)
}

func (d *Dispatcher) OnQueueOverflow(fn func(context.Context, event.QueueOverflow)) func() {
	return d.On(fn)
}

func (d *Dispatcher) hasRawFrameHandlers() bool {
	if d == nil {
		return false
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	return !d.closed && len(d.handlers["raw_frame"]) != 0
}

func (d *Dispatcher) Dispatch(ctx context.Context, ev any) error {
	if d == nil {
		return ErrDispatcherClosed
	}
	key, ok := eventKey(ev)
	if !ok {
		return fmt.Errorf("zalo: unsupported event %T", ev)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	d.mu.RLock()
	if d.closed {
		d.mu.RUnlock()
		return ErrDispatcherClosed
	}
	handlers := d.handlers[key]
	jobs := make([]dispatchJob, 0, len(handlers))
	for _, handler := range handlers {
		jobs = append(jobs, dispatchJob{ctx: ctx, fn: handler, ev: ev})
	}
	d.mu.RUnlock()
	for _, job := range jobs {
		select {
		case d.jobs <- job:
		case <-ctx.Done():
			return ctx.Err()
		case <-d.ctx.Done():
			return ErrDispatcherClosed
		}
	}
	return nil
}

// Close requests shutdown and may be called by a handler. Wait joins workers separately.
func (d *Dispatcher) Close() {
	if d == nil {
		return
	}
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return
	}
	d.closed = true
	d.cancel()
	d.mu.Unlock()
}

// Wait waits for workers to exit after Close. Call it outside event handlers.
func (d *Dispatcher) Wait() {
	if d != nil {
		d.workers.Wait()
	}
}

func (d *Dispatcher) worker() {
	defer d.workers.Done()
	for {
		select {
		case <-d.ctx.Done():
			return
		case job := <-d.jobs:
			if d.ctx.Err() != nil {
				return
			}
			func() {
				defer func() { _ = recover() }()
				job.fn(job.ctx, job.ev)
			}()
		}
	}
}

func eventKey(ev any) (string, bool) {
	switch ev.(type) {
	case event.Connected:
		return "connected", true
	case event.Disconnected:
		return "disconnected", true
	case error:
		return "error", true
	case event.Message:
		return "message", true
	case event.GroupMessage:
		return "group_message", true
	case event.Undo:
		return "undo", true
	case event.Reaction:
		return "reaction", true
	case event.Typing:
		return "typing", true
	case event.Delivered:
		return "delivered", true
	case event.Seen:
		return "seen", true
	case event.ReactionRead:
		return "reaction_read", true
	case event.ClearUnread:
		return "clear_unread", true
	case event.GroupControl:
		return "group_control", true
	case event.PollUpdate:
		return "poll_update", true
	case event.BoardUpdate:
		return "board_update", true
	case event.FriendControl:
		return "friend_control", true
	case event.CallSignal:
		return "call_signal", true
	case event.ControlEvent:
		return "control_event", true
	case event.CloudUpdate:
		return "cloud_update", true
	case event.SyncState:
		return "sync_state", true
	case event.E2EESignal:
		return "e2ee_signal", true
	case event.RawFrame:
		return "raw_frame", true
	case event.QueueOverflow:
		return "queue_overflow", true
	default:
		return "", false
	}
}
