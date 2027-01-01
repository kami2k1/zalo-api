package client

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/kami2k1/zalo-api/model"
)

const maxEarlyUploads = 256

type uploadCompletion struct {
	data    json.RawMessage
	expires time.Time
}

// A completion can arrive before the HTTP response carrying its file ID.
type uploadTracker struct {
	mu      sync.Mutex
	ready   map[string]uploadCompletion
	waiting map[string]chan json.RawMessage
}

func (u *uploadTracker) reset() {
	u.mu.Lock()
	defer u.mu.Unlock()
	for id, ch := range u.waiting {
		close(ch)
		delete(u.waiting, id)
	}
	clear(u.ready)
}

func (u *uploadTracker) complete(id string, raw json.RawMessage) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if ch := u.waiting[id]; ch != nil {
		delete(u.waiting, id)
		ch <- raw
		return
	}
	if u.ready == nil {
		u.ready = make(map[string]uploadCompletion)
	}
	now := time.Now()
	if len(u.ready) >= maxEarlyUploads {
		var first string
		for id, v := range u.ready {
			if !v.expires.After(now) {
				delete(u.ready, id)
				continue
			}
			if first == "" || v.expires.Before(u.ready[first].expires) {
				first = id
			}
		}
		if len(u.ready) >= maxEarlyUploads {
			delete(u.ready, first)
		}
	}
	u.ready[id] = uploadCompletion{raw, now.Add(time.Minute)}
}

func (c *Client) waitForUpload(ctx context.Context, id string) (json.RawMessage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.mu.RLock()
	listenCtx := c.eventCtx
	c.mu.RUnlock()
	u := &c.uploads
	u.mu.Lock()
	if result, ok := u.ready[id]; ok {
		delete(u.ready, id)
		if time.Now().Before(result.expires) {
			u.mu.Unlock()
			return result.data, nil
		}
	}
	if listenCtx == nil || u.waiting[id] != nil {
		u.mu.Unlock()
		return nil, fmt.Errorf("%w (fileId=%s)", ErrUploadPending, id)
	}
	if u.waiting == nil {
		u.waiting = make(map[string]chan json.RawMessage)
	}
	ch := make(chan json.RawMessage, 1)
	u.waiting[id] = ch
	u.mu.Unlock()
	defer func() {
		u.mu.Lock()
		if u.waiting[id] == ch {
			delete(u.waiting, id)
		}
		u.mu.Unlock()
	}()
	timer := time.NewTimer(10 * time.Second)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-listenCtx.Done():
		return nil, ErrSocketClosed
	case <-timer.C:
		return nil, fmt.Errorf("%w (fileId=%s)", ErrUploadPending, id)
	case data, ok := <-ch:
		if !ok {
			return nil, ErrSocketClosed
		}
		return data, nil
	}
}

func (s *FileService) finishUpload(ctx context.Context, req UploadChunkReq, data json.RawMessage) (json.RawMessage, error) {
	if req.TotalChunk > 1 && req.ChunkID != req.TotalChunk {
		return data, nil
	}
	if fieldString(data, "url", "fileUrl", "hdUrl", "normalUrl", "aac", "amr", "org", "hd") != "" {
		return data, nil
	}
	var info struct {
		ID model.ID `json:"fileId"`
	}
	if err := json.Unmarshal(data, &info); err != nil {
		return data, err
	}
	if info.ID.IsEmpty() {
		return data, ErrUploadPending
	}
	eventData, err := s.client.waitForUpload(ctx, info.ID.String())
	if err != nil {
		return data, err
	}
	var original, extra map[string]json.RawMessage
	if err := json.Unmarshal(data, &original); err != nil {
		return data, err
	}
	if err := json.Unmarshal(eventData, &extra); err != nil {
		return data, err
	}
	for key, value := range extra {
		if string(value) != `""` {
			original[key] = value
		}
	}
	return json.Marshal(original)
}
