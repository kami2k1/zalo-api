package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kami2k1/zalo-api/internal/ws"
	"github.com/kami2k1/zalo-api/model"
)

type socketRequest struct {
	cmd uint16
	id  string
}

type socketResult struct {
	data json.RawMessage
	err  error
}

type socketReply struct {
	ReqID        model.ID        `json:"reqId"`
	Data         json.RawMessage `json:"data"`
	ErrorCode    int             `json:"error_code"`
	ErrorMessage string          `json:"error_message"`
	Error        int             `json:"error"`
	Err          int             `json:"err"`
}

func (r socketReply) code() int {
	if r.ErrorCode != 0 {
		return r.ErrorCode
	}
	if r.Error != 0 {
		return r.Error
	}
	return r.Err
}

type socketRequests struct {
	mu      sync.Mutex
	pending map[socketRequest]chan socketResult
}

var lastSocketID atomic.Int64

func newRequestID() string {
	for {
		previous := lastSocketID.Load()
		id := max(time.Now().UnixNano(), previous+1)
		if lastSocketID.CompareAndSwap(previous, id) {
			return strconv.FormatInt(id, 10)
		}
	}
}

func (r *socketRequests) disconnect() {
	r.mu.Lock()
	defer r.mu.Unlock()
	for key, ch := range r.pending {
		delete(r.pending, key)
		ch <- socketResult{err: ErrSocketClosed}
	}
}

// Some error responses contain a JSON string in the outer data field.
// Unwrap only JSON objects. A returned string may also be ordinary content.
func replyObject(raw []byte) []byte {
	raw = bytes.TrimSpace(raw)
	if len(raw) > 0 && raw[0] == '"' {
		var encoded string
		if json.Unmarshal(raw, &encoded) != nil {
			return nil
		}
		raw = bytes.TrimSpace([]byte(encoded))
	}
	if len(raw) == 0 || raw[0] != '{' {
		return nil
	}
	return raw
}

func parseSocketReply(cmd uint16, payload []byte) (socketRequest, socketResult, bool) {
	origPayload := append(json.RawMessage(nil), payload...)
	var code int
	var message string
	var lastData json.RawMessage
	syncCommand := cmd == ws.CmdSyncMessageRequest || cmd == ws.CmdSyncMessageAckDelete || cmd == ws.CmdSyncMessageMobileWakeUp
	var statusErr error
	// Transport wrapper, optional stringified response, request envelope.
	for depth := 0; depth < 3; depth++ {
		payload = replyObject(payload)
		var envelope socketReply
		if payload == nil {
			break
		}
		if syncCommand {
			// A matching reqId can carry a rejection alongside data. Inspect
			// every layer, including this envelope, before resolving the RPC.
			var status syncSocketReply
			if json.Unmarshal(payload, &status) != nil {
				break
			}
			envelope.ReqID, envelope.Data = status.ReqID, status.Data
			if code == 0 && statusErr == nil {
				code, message, statusErr = status.status()
			}
		} else {
			if json.Unmarshal(payload, &envelope) != nil {
				break
			}
			if code == 0 {
				code, message = envelope.code(), envelope.ErrorMessage
			}
		}
		if len(envelope.Data) > 0 {
			lastData = append(json.RawMessage(nil), envelope.Data...)
		}
		if envelope.ReqID.IsEmpty() {
			payload = envelope.Data
			continue
		}
		key := socketRequest{cmd, envelope.ReqID.String()}
		result := socketResult{data: envelope.Data}
		if len(result.data) == 0 {
			result.data = append(json.RawMessage(nil), payload...)
		} else if code == 0 && isSignalRequest(cmd) {
			// Signal has a second status inside the matched request data.
			var body socketReply
			if data := replyObject(result.data); data != nil && json.Unmarshal(data, &body) == nil {
				result.data = data
				code, message = body.code(), body.ErrorMessage
				if cmd == 564 && body.ErrorCode == 0 && body.Error == 0 && body.Err == -1 {
					// PC maps a missing registration to two absent values.
					result.data = json.RawMessage(`{"keyId":null,"submitTs":null}`)
					code = 0
				}
			}
		}
		// Sync's request, disposal and wake-up replies may carry a nested
		// status below reqId. A successful outer delivery alone must not
		// start a confirmation wait or mark a rejected disposal complete.
		if code == 0 && statusErr == nil && syncCommand {
			code, message, statusErr = syncReplyStatus(envelope.Data)
		}
		if statusErr != nil {
			result.err = statusErr
		} else if code != 0 {
			result.err = &APIError{ServiceCode: int(cmd), ErrorCode: code, Message: message, Data: result.data}
		}
		return key, result, true
	}
	if cmd == ws.CmdPingActive {
		key := socketRequest{cmd: ws.CmdPingActive, id: "cmd_4"}
		result := socketResult{data: lastData}
		if len(result.data) == 0 {
			result.data = origPayload
		}
		if code != 0 {
			result.err = &APIError{ServiceCode: int(cmd), ErrorCode: code, Message: message, Data: result.data}
		}
		return key, result, true
	}
	return socketRequest{}, socketResult{}, false
}

type syncSocketReply struct {
	ReqID        model.ID        `json:"reqId"`
	Data         json.RawMessage `json:"data"`
	ErrorCode    model.ID        `json:"error_code"`
	AltCode      model.ID        `json:"errorCode"`
	Code         model.ID        `json:"code"`
	Error        model.ID        `json:"error"`
	Err          model.ID        `json:"err"`
	ErrorMessage string          `json:"error_message"`
	Message      string          `json:"message"`
}

func (r syncSocketReply) status() (int, string, error) {
	for _, raw := range []model.ID{r.ErrorCode, r.AltCode, r.Error, r.Err, r.Code} {
		if raw == "" {
			continue
		}
		n, err := strconv.Atoi(raw.String())
		if err != nil {
			return 0, "", errors.New("zalo: invalid sync reply status")
		}
		if n != 0 {
			if r.ErrorMessage != "" {
				return n, r.ErrorMessage, nil
			}
			return n, r.Message, nil
		}
	}
	return 0, "", nil
}

func syncReplyStatus(raw json.RawMessage) (int, string, error) {
	for range 4 {
		obj := replyObject(raw)
		if obj == nil {
			break
		}
		var status syncSocketReply
		if json.Unmarshal(obj, &status) != nil {
			return 0, "", errors.New("zalo: invalid sync response envelope")
		}
		if code, message, err := status.status(); code != 0 || err != nil {
			return code, message, err
		}
		raw = status.Data
	}
	return 0, "", nil
}

func isSignalRequest(cmd uint16) bool {
	switch cmd {
	case 540, 541, 542, 543, 544, 560, 561, 562, 563, 564:
		return true
	}
	return false
}

func (r *socketRequests) resolve(cmd uint16, payload []byte) {
	r.mu.Lock()
	active := len(r.pending) > 0
	r.mu.Unlock()
	if !active {
		return
	}
	key, result, ok := parseSocketReply(cmd, payload)
	if !ok {
		return
	}
	r.mu.Lock()
	ch := r.pending[key]
	delete(r.pending, key)
	r.mu.Unlock()
	if ch == nil {
		return
	}
	ch <- result
}

func (c *Client) requestSocket(ctx context.Context, cmd uint16, payload map[string]any, timeout time.Duration) (json.RawMessage, error) {
	return c.requestSocketSub(ctx, cmd, 0, payload, timeout)
}

func (c *Client) requestSocketSub(ctx context.Context, cmd uint16, subCmd uint8, payload map[string]any, timeout time.Duration) (json.RawMessage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var reqID string
	if cmd == ws.CmdPingActive {
		reqID = "cmd_4"
	} else {
		prefix := "req_"
		if isSignalRequest(cmd) {
			prefix = "signal_req_"
		}
		reqID = prefix + newRequestID()
	}
	key := socketRequest{cmd, reqID}
	ch := make(chan socketResult, 1)
	c.mu.RLock()
	conn, listenCtx := c.socket, c.eventCtx
	if c.closed || conn == nil || listenCtx == nil || !c.authenticated {
		c.mu.RUnlock()
		return nil, ErrSocketClosed
	}
	r := &c.requests
	r.mu.Lock()
	if r.pending == nil {
		r.pending = make(map[socketRequest]chan socketResult)
	}
	r.pending[key] = ch
	r.mu.Unlock()
	c.mu.RUnlock()
	defer func() {
		r.mu.Lock()
		if r.pending[key] == ch {
			delete(r.pending, key)
		}
		r.mu.Unlock()
	}()
	data := maps.Clone(payload)
	if data == nil {
		data = map[string]any{}
	}
	data["reqId"] = key.id
	if err := conn.Send(ctx, cmd, subCmd, data); err != nil {
		return nil, err
	}
	select {
	case reply := <-ch:
		return reply.data, reply.err
	case <-listenCtx.Done():
		return nil, ErrSocketClosed
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// GetMediaUploadURL requests a media upload destination on the active WebSocket.
func (s *FileService) GetMediaUploadURL(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, ErrSocketClosed
	}
	if len(payload) == 0 {
		return nil, errors.New("zalo: media upload parameters required")
	}
	return s.client.requestSocket(ctx, 800, payload, 2*time.Second)
}
