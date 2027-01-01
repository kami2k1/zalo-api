package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/kami2k1/zalo-api/event"
	"github.com/kami2k1/zalo-api/internal/ws"
	"github.com/kami2k1/zalo-api/model"
)

func (c *Client) Listen(ctx context.Context) error {
	if c == nil {
		return ErrNotAuthenticated
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if !c.isAuthenticated() {
		return ErrNotAuthenticated
	}
	endpoint := c.registry.CurrentWSURL()
	if endpoint == "" {
		return errors.New("zalo: no WebSocket endpoint in server config")
	}
	c.mu.Lock()
	if !c.authenticated {
		c.mu.Unlock()
		return ErrNotAuthenticated
	}
	if c.closed {
		c.mu.Unlock()
		return errors.New("zalo: client is closed")
	}
	if c.socket != nil {
		c.mu.Unlock()
		return ws.ErrAlreadyListening
	}
	listenCtx, cancelListen := context.WithCancel(ctx)
	c.socketCancel = cancelListen
	c.eventCtx = listenCtx
	conn, err := ws.New(ws.Config{
		URL: endpoint,
		URLProvider: func(attempt int) string {
			if attempt == 0 {
				return c.registry.CurrentWSURL()
			}
			return c.registry.RotateWSURL()
		},
		HTTPClient: c.http.HTTPClient(),
		Jar:        c.jar,
		OnConnected: func(endpoint string, reconnected bool) {
			_ = c.Handle.Dispatch(c.currentEventContext(), event.Connected{Endpoint: endpoint, Reconnected: reconnected})
		},
		OnDisconnected: func(code int, err error, willRetry bool) {
			c.requests.disconnect()
			c.uploads.reset()
			c.queueCursors.resetSessionPagination()
			_ = c.Handle.Dispatch(c.currentEventContext(), event.Disconnected{Code: code, Err: err, WillRetry: willRetry})
		},
		OnError: func(err error) {
			_ = c.Handle.Dispatch(c.currentEventContext(), err)
		},
		OnFrame: c.handleSocketFrame,
	})
	if err != nil {
		c.socketCancel = nil
		c.eventCtx = nil
		c.mu.Unlock()
		cancelListen()
		return err
	}
	c.socket = conn
	c.mu.Unlock()
	defer func() {
		cancelListen()
		c.requests.disconnect()
		c.uploads.reset()
		c.queueCursors.resetSessionPagination()
		c.mu.Lock()
		if c.socket == conn {
			c.socket = nil
		}
		c.socketCancel = nil
		c.eventCtx = nil
		c.mu.Unlock()
		_ = conn.Close()
	}()
	return conn.Run(listenCtx)
}

func (c *Client) currentEventContext() context.Context {
	c.mu.RLock()
	ctx := c.eventCtx
	c.mu.RUnlock()
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

func (c *Client) handleSocketFrame(frame ws.Frame, payload []byte) {
	ctx := c.currentEventContext()
	c.requests.resolve(frame.Cmd, payload)
	if c.Handle.hasRawFrameHandlers() {
		_ = c.Handle.Dispatch(ctx, event.RawFrame{Version: frame.Version, Cmd: frame.Cmd, SubCmd: frame.SubCmd, Payload: append(json.RawMessage(nil), payload...)})
	}
	switch frame.Cmd {
	case ws.CmdAuthen:
		c.queueCursors.resetSessionPagination()
		var authData struct {
			ErrorCode int `json:"error_code"`
			Data      struct {
				QCmds     []json.RawMessage          `json:"qCmds"`
				CtrlQCmds []json.RawMessage          `json:"ctrl_qCmds"`
				BkCmds    map[string]json.RawMessage `json:"bk_cmds"`
			} `json:"data"`
		}
		if err := json.Unmarshal(payload, &authData); err != nil {
			_ = c.Handle.Dispatch(ctx, err)
			return
		}
		if c.config.SkipOldMessages {
			return
		}
		queues := make([]authenQueueEntry, 0, len(authData.Data.QCmds)+len(authData.Data.CtrlQCmds))
		for _, rawQueue := range authData.Data.QCmds {
			entry, ok := parseAuthenQueueEntry(rawQueue)
			if !ok {
				continue
			}
			queues = append(queues, entry)
		}
		for _, rawQueue := range authData.Data.CtrlQCmds {
			entry, ok := parseAuthenQueueEntry(rawQueue)
			if !ok {
				continue
			}
			queues = append(queues, entry)
		}
		for _, queue := range queues {
			primaryKey := FormatQueueKey(queue.Cmd, queue.SubCmd)
			if rawBk, hasBk := authData.Data.BkCmds[primaryKey]; hasBk {
				if bkCmd, bkSubCmd, ok := parseBackupQueueTarget(rawBk); ok {
					bkKey := FormatQueueKey(bkCmd, bkSubCmd)
					primCur := c.queueCursors.loadForRequest(primaryKey)
					bkCur := c.queueCursors.loadForRequest(bkKey)
					if primCur.LastActionID == "1" && bkCur.LastActionID != "1" {
						queue.Cmd = bkCmd
						queue.SubCmd = bkSubCmd
					}
				}
			}
			if isNoneIDsQueue(queue.Cmd) {
				c.requestOffline(queue.Cmd, queue.SubCmd, true, model.ID("1"), []model.ID{})
				continue
			}
			// AUTHEN advertises available queues. Its head is not proof the
			// desktop has received every action while disconnected. Match
			// doGetOffline(first=true) and resume at the saved local cursor.
			saved := c.queueCursors.loadForRequest(FormatQueueKey(queue.Cmd, queue.SubCmd))
			c.requestOffline(queue.Cmd, queue.SubCmd, true, saved.LastActionID, saved.PreIDs)
		}
		return
	case ws.CmdPushOneOne, ws.CmdPushGroup, ws.CmdPushMissMessage, 551, 552, ws.CmdGetMessage,
		ws.CmdOfflineOneOne, ws.CmdOfflineGroup, ws.CmdOfflineBackupOneOne, ws.CmdOfflineBackupGroup:
		c.handlePushFrame(frame, c.unwrapSocketPayload(payload))
		return
	case ws.CmdOfflineE2EEOneOne, ws.CmdOfflineE2EEGroupMsg, ws.CmdOfflineE2EEWeb,
		ws.CmdOfflineBackupE2EEOneOne, ws.CmdOfflineBackupE2EEWeb:
		_ = c.Handle.Dispatch(ctx, event.E2EESignal{Cmd: frame.Cmd, SubCmd: frame.SubCmd, Raw: append(json.RawMessage(nil), payload...)})
		c.handlePushFrame(frame, c.unwrapSocketPayload(payload))
		return
	case ws.CmdOfflineE2EESession, ws.CmdOfflineE2EESessionWeb:
		_ = c.Handle.Dispatch(ctx, event.E2EESignal{Cmd: frame.Cmd, SubCmd: frame.SubCmd, Raw: append(json.RawMessage(nil), payload...)})
		c.processOfflineQueueMeta(frame, c.unwrapSocketPayload(payload), false)
		return
	case ws.CmdOfflineAckOneOne, ws.CmdOfflineAckGroup:
		_ = c.Handle.Dispatch(ctx, event.E2EESignal{Cmd: frame.Cmd, SubCmd: frame.SubCmd, Raw: append(json.RawMessage(nil), payload...)})
		unwrapped := c.unwrapSocketPayload(payload)
		isGroup := frame.Cmd == ws.CmdOfflineAckGroup
		c.handleStatusFrame(frame, unwrapped)
		c.handleQueueDeliveries(isGroup, unwrapped)
		c.processOfflineQueueMeta(frame, unwrapped, isGroup)
		return
	case ws.CmdAckOneOne, ws.CmdAckGroup:
		// Server acknowledgement replies for client-sent 557/558 ACKs are
		// already resolved by requests.resolve and forwarded to OnRawFrame.
		return
	case ws.CmdHasMessage:
		c.handleHasMessage(c.unwrapSocketPayload(payload))
		return
	case 502, 504, 522, 524, 553, 554:
		if frame.Cmd == 553 || frame.Cmd == 554 {
			_ = c.Handle.Dispatch(ctx, event.E2EESignal{Cmd: frame.Cmd, SubCmd: frame.SubCmd, Raw: append(json.RawMessage(nil), payload...)})
		}
		c.handleStatusFrame(frame, c.unwrapSocketPayload(payload))
		return
	case 3000:
		_ = c.Handle.Dispatch(ctx, &APIError{ErrorCode: 3000, Message: "maximum WebSocket connections"})
		return
	case 600, 601, 602, ws.CmdOfflineControl, ws.CmdOfflineVoIP,
		ws.CmdOfflineReactOneOne, ws.CmdOfflineReactGroup, 612, 613, 614:
		c.handleControlFrame(frame, c.unwrapSocketPayload(payload))
		return
	case 620, 621, 623:
		_ = c.Handle.Dispatch(ctx, event.CloudUpdate{Cmd: frame.Cmd, SubCmd: frame.SubCmd, Raw: append(json.RawMessage(nil), payload...)})
		return
	case ws.CmdSyncMessageRequest, ws.CmdSyncMessageAckDelete, ws.CmdSyncMessageMobileWakeUp,
		630, 631, 632, 633, 634:
		unwrapped := c.unwrapSocketPayload(payload)
		var meta struct {
			TS         json.RawMessage `json:"ts"`
			Act        string          `json:"act"`
			ActType    string          `json:"act_type"`
			ActTypeAlt string          `json:"actType"`
			Data       json.RawMessage `json:"data"`
		}
		_ = json.Unmarshal(unwrapped, &meta)
		actType := meta.ActType
		if actType == "" {
			actType = meta.ActTypeAlt
		}
		dataCopy := unwrapJSONObjectString(meta.Data)
		if len(dataCopy) == 0 || bytes.Equal(bytes.TrimSpace(dataCopy), []byte("null")) {
			dataCopy = append(json.RawMessage(nil), unwrapped...)
		}
		_ = c.Handle.Dispatch(ctx, event.SyncState{
			Cmd:         frame.Cmd,
			SubCmd:      frame.SubCmd,
			Action:      meta.Act,
			TimestampMS: parseWireInt64(meta.TS),
			ActType:     actType,
			Data:        dataCopy,
			Raw:         append(json.RawMessage(nil), payload...),
		})
		return
	case 535, 540, 541, 542, 543, 544, 545, 546, 547, 548, 549, 550, 559, 560, 561, 562, 563, 564, 580, 581, 582:
		_ = c.Handle.Dispatch(ctx, event.E2EESignal{Cmd: frame.Cmd, SubCmd: frame.SubCmd, Raw: append(json.RawMessage(nil), payload...)})
		return
	}
}

func (c *Client) handlePushPayload(cmd uint16, payload []byte) {
	c.handlePushFrame(ws.Frame{Version: ws.DefaultVersion, Cmd: cmd}, payload)
}

func (c *Client) handlePushFrame(frame ws.Frame, payload []byte) {
	var batch struct {
		Msgs              []json.RawMessage           `json:"msgs"`
		AllMsgs           []json.RawMessage           `json:"allmsgs"`
		GroupMsgs         []json.RawMessage           `json:"groupMsgs"`
		PageMsgs          []json.RawMessage           `json:"pageMsgs"`
		Seens             []json.RawMessage           `json:"seens"`
		Delivereds        []json.RawMessage           `json:"delivereds"`
		GroupSeens        []json.RawMessage           `json:"groupSeens"`
		ClearUnreads      []json.RawMessage           `json:"clearUnreads"`
		QueueStatus       map[string]queueStatusEntry `json:"queueStatus"`
		LastActionID      model.ID                    `json:"lastActionId"`
		LastActionIDOther model.ID                    `json:"lastActionIdOther"`
		More              json.RawMessage             `json:"more"`
	}
	if err := json.Unmarshal(payload, &batch); err != nil {
		_ = c.Handle.Dispatch(c.currentEventContext(), err)
		return
	}
	isGroup := isGroupQueueCmd(frame.Cmd)
	isE2EE := isE2EEQueueCmd(frame.Cmd)
	offline := isOfflinePullCmd(frame.Cmd)
	messages := append([]json.RawMessage(nil), batch.Msgs...)
	messages = append(messages, batch.AllMsgs...)
	groupStart := len(messages)
	messages = append(messages, batch.GroupMsgs...)
	groupEnd := len(messages)
	messages = append(messages, batch.PageMsgs...)
	for index, raw := range messages {
		var msg model.Message
		if err := json.Unmarshal(raw, &msg); err != nil {
			_ = c.Handle.Dispatch(c.currentEventContext(), err)
			continue
		}
		msg.IsGroup = isGroup || msg.IsGroup || (index >= groupStart && index < groupEnd)
		msg.IsE2EE = msg.IsE2EE || isE2EE
		msg.Raw = append(json.RawMessage(nil), raw...)
		isSelf := msg.UIDFrom == "0" || msg.UIDFrom == c.SelfID()
		if msg.UIDFrom == "0" {
			msg.UIDFrom = c.SelfID()
		}
		if !msg.IsGroup && msg.IDTo == "0" {
			msg.IDTo = c.SelfID()
		}
		if msg.Quote != nil && msg.Quote.OwnerID == "0" {
			msg.Quote.OwnerID = c.SelfID()
		}
		if msg.MsgType == model.MsgTypeUndo {
			var undoContent struct {
				GlobalMsgID model.ID `json:"globalMsgId"`
				CliMsgID    model.ID `json:"cliMsgId"`
			}
			_ = json.Unmarshal(msg.RawContent, &undoContent)
			groupID := model.ID("")
			if msg.IsGroup {
				groupID = msg.IDTo.WithGroupPrefix()
			}
			// The envelope has its own client ID. Only content identifies
			// the original message (PC keeps the fallback scoped to
			// conversation, sender and content.cliMsgId).
			cliID := undoContent.CliMsgID.String()
			_ = c.Handle.Dispatch(c.currentEventContext(), event.Undo{
				MsgID:       msg.MsgID,
				CliMsgID:    cliID,
				GlobalMsgID: undoContent.GlobalMsgID,
				UIDFrom:     msg.UIDFrom,
				IDTo:        msg.IDTo,
				GroupID:     groupID,
				IsGroup:     msg.IsGroup,
				IsSelf:      isSelf,
				Timestamp:   msg.Timestamp,
				Raw:         msg.Raw,
			})
		}
		if msg.IsGroup {
			groupID := msg.IDTo.WithGroupPrefix()
			_ = c.Handle.Dispatch(c.currentEventContext(), event.GroupMessage{Message: msg, GroupID: groupID, IsSelf: isSelf, Offline: offline})
		} else {
			_ = c.Handle.Dispatch(c.currentEventContext(), event.Message{Message: msg, IsSelf: isSelf, Offline: offline})
		}
	}
	for _, raw := range batch.Seens {
		c.dispatchReadEvent(raw, isGroup, true)
	}
	for _, raw := range batch.Delivereds {
		c.dispatchReadEvent(raw, isGroup, false)
	}
	for _, raw := range batch.GroupSeens {
		c.dispatchReadEvent(raw, true, true)
	}
	for _, raw := range batch.ClearUnreads {
		c.dispatchClearUnread(raw, isGroup)
	}
	c.finalizeOfflineQueueMeta(frame, payload, isGroup, batch.QueueStatus, batch.LastActionID, batch.LastActionIDOther, batch.More)
}

func (c *Client) processOfflineQueueMeta(frame ws.Frame, payload []byte, defaultGroup bool) {
	var meta struct {
		QueueStatus       map[string]queueStatusEntry `json:"queueStatus"`
		LastActionID      model.ID                    `json:"lastActionId"`
		LastActionIDOther model.ID                    `json:"lastActionIdOther"`
		More              json.RawMessage             `json:"more"`
	}
	if json.Unmarshal(payload, &meta) != nil {
		return
	}
	c.finalizeOfflineQueueMeta(frame, payload, defaultGroup, meta.QueueStatus, meta.LastActionID, meta.LastActionIDOther, meta.More)
}

func (c *Client) finalizeOfflineQueueMeta(frame ws.Frame, payload []byte, defaultGroup bool, queueStatus map[string]queueStatusEntry, lastActionID model.ID, lastActionIDOther model.ID, rawMore json.RawMessage) {
	frameQueueKey := FormatQueueKey(frame.Cmd, frame.SubCmd)
	frameKeyUpdated := false
	var evictedQueues []string
	var previous map[string]model.ID
	anyGroupEvicted := false

	for queueName, status := range queueStatus {
		if status.isEvicted() {
			if previous == nil {
				previous = make(map[string]model.ID)
			}
			previous[queueName] = c.queueCursors.loadForRequest(queueName).LastActionID
		}
		ids := extractQueueStatusIDs(status.IDs)
		lastID := status.LastID
		if !isValidActionID(lastID) && queueName == frameQueueKey {
			lastID = lastActionID
		}
		if _, _, err := c.queueCursors.record(queueName, lastID, ids); err != nil {
			c.logger.Debug("save WS queue cursor failed", "queue", queueName, "error", err)
		}
		if queueName == frameQueueKey {
			frameKeyUpdated = true
		}
		if status.isEvicted() {
			evictedQueues = append(evictedQueues, queueName)
			if isGroupQueueKey(queueName) {
				anyGroupEvicted = true
			}
		}
	}

	if isOfflinePullCmd(frame.Cmd) && !isNoneIDsQueue(frame.Cmd) {
		if isValidActionID(lastActionID) {
			if _, _, err := c.queueCursors.record(frameQueueKey, lastActionID, nil); err != nil {
				c.logger.Debug("save WS offline cursor failed", "queue", frameQueueKey, "error", err)
			}
			frameKeyUpdated = true
		} else if !frameKeyUpdated && isValidActionID(lastActionIDOther) {
			if _, _, err := c.queueCursors.record(frameQueueKey, lastActionIDOther, nil); err != nil {
				c.logger.Debug("save WS offline cursor failed", "queue", frameQueueKey, "error", err)
			}
		}
	}

	if len(evictedQueues) > 0 {
		sort.Strings(evictedQueues)
		_ = c.Handle.Dispatch(c.currentEventContext(), event.QueueOverflow{
			Cmd:             frame.Cmd,
			SubCmd:          frame.SubCmd,
			Queues:          evictedQueues,
			PreviousLastIDs: previous,
			IsGroup:         defaultGroup || anyGroupEvicted,
			Raw:             append(json.RawMessage(nil), payload...),
		})
	}

	more, _ := parseFlexibleBool(rawMore)
	if more && isOfflinePullCmd(frame.Cmd) {
		nextCandidate := lastActionID
		if !isValidActionID(nextCandidate) {
			if st, ok := queueStatus[frameQueueKey]; ok && isValidActionID(st.LastID) {
				nextCandidate = st.LastID
			}
		}
		if nextCur, ok := c.queueCursors.nextPageCursor(frame.Cmd, frame.SubCmd, nextCandidate); ok {
			c.requestOffline(frame.Cmd, frame.SubCmd, false, nextCur.LastActionID, nextCur.PreIDs)
		}
	}
}

func (c *Client) dispatchClearUnread(raw json.RawMessage, defaultGroup bool) {
	var item struct {
		LastMsgID model.ID
		Type, Sct json.RawMessage
		ConvID    model.ID        `json:"convId"`
		GroupID   model.ID        `json:"groupId"`
		IDTo      model.ID        `json:"idTo"`
		IsGroup   json.RawMessage `json:"isGroup"`
	}
	if json.Unmarshal(raw, &item) != nil {
		return
	}
	convID := item.ConvID
	if convID.IsEmpty() {
		convID = item.GroupID
	}
	if convID.IsEmpty() {
		convID = item.IDTo
	}
	if convID.IsEmpty() {
		return
	}
	isGroup := defaultGroup || !item.GroupID.IsEmpty() || strings.HasPrefix(convID.String(), "g")
	if len(item.IsGroup) > 0 {
		s := strings.TrimSpace(string(item.IsGroup))
		isGroup = s == "true" || s == "1" || s == `"1"` || s == `"true"`
	}
	scope := parseWireInt64(item.Sct)
	_ = c.Handle.Dispatch(c.currentEventContext(), event.ClearUnread{
		LastMsgID: item.LastMsgID,
		Subchat:   parseWireInt64(item.Type) == 2 && scope >= 1 && scope <= 3,
		ConvID:    convID,
		IsGroup:   isGroup,
		Raw:       append(json.RawMessage(nil), raw...),
	})
}

func parseWireInt64(raw json.RawMessage) int64 {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return 0
	}
	var n int64
	if json.Unmarshal(trimmed, &n) == nil {
		return n
	}
	var f float64
	if json.Unmarshal(trimmed, &f) == nil {
		return int64(f)
	}
	var s string
	if json.Unmarshal(trimmed, &s) == nil {
		n, _ = strconv.ParseInt(strings.TrimSpace(s), 10, 64)
		return n
	}
	return 0
}

func parseWireBoolJSON(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return false
	}
	var b bool
	if json.Unmarshal(trimmed, &b) == nil {
		return b
	}
	var n int64
	if json.Unmarshal(trimmed, &n) == nil {
		return n != 0
	}
	var s string
	if json.Unmarshal(trimmed, &s) == nil {
		s = strings.TrimSpace(strings.ToLower(s))
		return s == "1" || s == "true"
	}
	return false
}

func firstNonSelfID(ids []model.ID, selfID model.ID) model.ID {
	for _, id := range ids {
		if !id.IsEmpty() && id != "0" && (selfID.IsEmpty() || id != selfID) {
			return id
		}
	}
	return ""
}

func (c *Client) dispatchReadEvent(raw json.RawMessage, group bool, seen bool) {
	r, ok := DecodeMessageReceipt(raw, c.SelfID(), group, seen)
	if !ok {
		return
	}
	if r.Seen {
		_ = c.Handle.Dispatch(c.currentEventContext(), event.Seen{
			MsgID: r.MsgID, CliMsgID: r.CliMsgID, ConvID: r.ConvID, IsGroup: r.IsGroup,
			SeenUIDs: r.UIDs, GlobalOnly: r.GlobalOnly, Timestamp: r.Timestamp, Raw: append(json.RawMessage(nil), raw...),
		})
		return
	}
	_ = c.Handle.Dispatch(c.currentEventContext(), event.Delivered{
		MsgID: r.MsgID, CliMsgID: r.CliMsgID, ConvID: r.ConvID, IsGroup: r.IsGroup,
		DeliveredUIDs: r.UIDs, GlobalOnly: r.GlobalOnly, Timestamp: r.Timestamp, Raw: append(json.RawMessage(nil), raw...),
	})
}

// MessageReceipt describes the remote party's delivery or read status for an
// outgoing message. Only clearUnreads updates our own unread count.
type MessageReceipt struct {
	MsgID, ConvID model.ID
	CliMsgID      string
	IsGroup, Seen bool
	GlobalOnly    bool
	UIDs          []model.ID
	Timestamp     int64
}

// DecodeMessageReceipt normalizes a seens, delivereds or groupSeens item
// from a preload response or a live frame, without dispatching any events.
func DecodeMessageReceipt(raw json.RawMessage, selfID model.ID, group, seen bool) (MessageReceipt, bool) {
	var item struct {
		MsgID         model.ID        `json:"msgId"`
		GlobalMsgID   model.ID        `json:"globalMsgId"`
		RealMsgID     model.ID        `json:"realMsgId"`
		CliMsgID      model.ID        `json:"cliMsgId"`
		ConvID        model.ID        `json:"convId"`
		GroupID       model.ID        `json:"groupId"`
		ThreadID      model.ID        `json:"threadId"`
		IDTo          model.ID        `json:"idTo"`
		UIDFrom       model.ID        `json:"uidFrom"`
		SeenFlag      json.RawMessage `json:"seen"`
		IsGroup       json.RawMessage `json:"isGroup"`
		TS            json.RawMessage `json:"ts"`
		ReceiveAt     json.RawMessage `json:"receiveAt"`
		UIDs          []model.ID      `json:"seenUids"`
		DeliveredUIDs []model.ID      `json:"deliveredUids"`
	}
	if err := json.Unmarshal(raw, &item); err != nil {
		return MessageReceipt{}, false
	}
	msgID := item.MsgID
	if msgID.IsEmpty() || msgID == "0" {
		msgID = item.GlobalMsgID
	}
	if msgID.IsEmpty() || msgID == "0" {
		msgID = item.RealMsgID
	}
	hasGroupID := !item.GroupID.IsEmpty() && item.GroupID != "0"
	isGroup := group || parseWireBoolJSON(item.IsGroup) || hasGroupID || strings.HasPrefix(item.ConvID.String(), "g")
	isSeen := seen || parseWireBoolJSON(item.SeenFlag) || len(item.UIDs) > 0

	// The account's own device can acknowledge a message. Its receipt does
	// not show that another participant read or received our outgoing text.
	filterPeers := func(ids []model.ID) []model.ID {
		out := ids[:0]
		for _, id := range ids {
			if !id.IsEmpty() && id != "0" && (selfID.IsEmpty() || strings.TrimPrefix(id.String(), "u") != strings.TrimPrefix(selfID.String(), "u")) {
				out = append(out, id)
			}
		}
		return out
	}
	hadReaders, hadRecipients := len(item.UIDs) > 0, len(item.DeliveredUIDs) > 0
	item.UIDs, item.DeliveredUIDs = filterPeers(item.UIDs), filterPeers(item.DeliveredUIDs)
	if (isSeen && hadReaders && len(item.UIDs) == 0) || (!hadReaders && hadRecipients && len(item.DeliveredUIDs) == 0) {
		return MessageReceipt{}, false
	}

	convID := item.ConvID
	if (convID.IsEmpty() || convID == "0") && hasGroupID {
		convID = item.GroupID
	}
	if convID.IsEmpty() || convID == "0" {
		convID = item.ThreadID
	}
	if convID.IsEmpty() || convID == "0" {
		convID = item.IDTo
	}
	if convID == "0" {
		convID = ""
	}
	// A member's UID is not a group ID. A malformed group receipt cannot
	// be attributed to a conversation by looking at its list of readers.
	if isGroup && convID.IsEmpty() {
		return MessageReceipt{}, false
	}
	if convID.IsEmpty() {
		convID = firstNonSelfID(item.UIDs, selfID)
	}
	if convID.IsEmpty() {
		convID = firstNonSelfID(item.DeliveredUIDs, selfID)
	}
	if convID.IsEmpty() && !item.UIDFrom.IsEmpty() && item.UIDFrom != "0" && (selfID.IsEmpty() || item.UIDFrom != selfID) {
		convID = item.UIDFrom
	}
	if convID.IsEmpty() && len(item.UIDs) > 0 {
		convID = item.UIDs[0]
	}
	if convID.IsEmpty() && len(item.DeliveredUIDs) > 0 {
		convID = item.DeliveredUIDs[0]
	}
	if convID.IsEmpty() && !item.UIDFrom.IsEmpty() && item.UIDFrom != "0" {
		convID = item.UIDFrom
	}

	ts := parseWireInt64(item.ReceiveAt)
	if ts == 0 {
		ts = parseWireInt64(item.TS)
	}
	if convID.IsEmpty() || convID == "0" || ((msgID.IsEmpty() || msgID == "0") && (item.CliMsgID.IsEmpty() || item.CliMsgID == "0") && ts <= 0) {
		return MessageReceipt{}, false
	}
	r := MessageReceipt{MsgID: msgID, CliMsgID: item.CliMsgID.String(), ConvID: convID, IsGroup: isGroup, Seen: isSeen, Timestamp: ts, UIDs: item.DeliveredUIDs}
	r.GlobalOnly = (item.MsgID.IsEmpty() || item.MsgID == "0") && !msgID.IsEmpty() && msgID != "0"
	if r.MsgID == "0" {
		r.MsgID = ""
	}
	if r.CliMsgID == "0" {
		r.CliMsgID = ""
	}
	if isSeen {
		seenUIDs := item.UIDs
		// A group can report that the message was read without naming
		// the reader. Its delivery list is not a list of readers.
		if len(seenUIDs) == 0 && !isGroup && len(item.DeliveredUIDs) > 0 {
			seenUIDs = item.DeliveredUIDs
		}
		if len(seenUIDs) == 0 && !isGroup && !convID.IsEmpty() {
			seenUIDs = []model.ID{convID}
		}
		r.UIDs = seenUIDs
	}
	return r, true
}

func (c *Client) handleStatusFrame(frame ws.Frame, payload []byte) {
	var status struct {
		Seens        []json.RawMessage `json:"seens"`
		Delivereds   []json.RawMessage `json:"delivereds"`
		GroupSeens   []json.RawMessage `json:"groupSeens"`
		ClearUnreads []json.RawMessage `json:"clearUnreads"`
		Data         json.RawMessage   `json:"data"`
	}
	if err := json.Unmarshal(payload, &status); err != nil {
		_ = c.Handle.Dispatch(c.currentEventContext(), err)
		return
	}
	group := frame.Cmd == 522 || frame.Cmd == 524 || frame.Cmd == 554 || frame.Cmd == ws.CmdOfflineAckGroup
	for _, item := range status.Seens {
		c.dispatchReadEvent(item, group, true)
	}
	for _, item := range status.Delivereds {
		c.dispatchReadEvent(item, group, false)
	}
	if (frame.Cmd == ws.CmdOfflineAckOneOne || frame.Cmd == ws.CmdOfflineAckGroup) &&
		len(status.Delivereds) == 0 && len(status.Seens) == 0 && len(status.Data) > 0 {
		var dataItems []json.RawMessage
		if json.Unmarshal(status.Data, &dataItems) == nil {
			for _, item := range dataItems {
				c.dispatchReadEvent(item, group, false)
			}
		}
	}
	for _, item := range status.GroupSeens {
		c.dispatchReadEvent(item, true, true)
	}
	for _, raw := range status.ClearUnreads {
		c.dispatchClearUnread(raw, group)
	}
}

func reactionIconForType(rType int) model.ReactionIcon {
	switch rType {
	case 0:
		return model.ReactHaha
	case 2:
		return model.ReactCry
	case 3:
		return model.ReactLike
	case 5:
		return model.ReactHeart
	case 20:
		return model.ReactAngry
	case 32:
		return model.ReactWow
	case -1:
		return model.ReactClear
	default:
		return ""
	}
}

func (c *Client) dispatchReactionItem(ctx context.Context, raw json.RawMessage, isGroup bool) bool {
	var wire struct {
		ActionID model.ID        `json:"actionId"`
		MsgID    model.ID        `json:"msgId"`
		CliMsgID model.ID        `json:"cliMsgId"`
		UIDFrom  model.ID        `json:"uidFrom"`
		IDTo     model.ID        `json:"idTo"`
		IsGroup  model.ID        `json:"isGroup"`
		GroupID  model.ID        `json:"groupId"`
		RIcon    string          `json:"rIcon"`
		RType    *int            `json:"rType"`
		TS       json.RawMessage `json:"ts"`
		Content  json.RawMessage `json:"content"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		return false
	}
	var nested struct {
		RMsg []struct {
			GMsgID model.ID `json:"gMsgID"`
			CMsgID model.ID `json:"cMsgID"`
		} `json:"rMsg"`
		RIcon string `json:"rIcon"`
		RType *int   `json:"rType"`
	}
	if len(wire.Content) > 0 {
		var contentStr string
		if json.Unmarshal(wire.Content, &contentStr) == nil {
			_ = json.Unmarshal([]byte(contentStr), &nested)
		} else {
			_ = json.Unmarshal(wire.Content, &nested)
		}
	}
	icon := wire.RIcon
	var rType int
	hasRType := false
	if wire.RType != nil {
		rType = *wire.RType
		hasRType = true
	}
	if icon == "" && nested.RIcon != "" {
		icon = nested.RIcon
	}
	if nested.RType != nil && (!hasRType || wire.RIcon == "") {
		rType = *nested.RType
		hasRType = true
	}
	// Distinguish explicit rType == -1 Clear from an empty rIcon with a valid rType.
	if hasRType && rType == -1 {
		icon = string(model.ReactClear)
	} else if icon == "" && hasRType && rType >= 0 {
		icon = string(reactionIconForType(rType))
	}

	type reactTarget struct {
		msgID model.ID
		cliID string
	}
	var targets []reactTarget
	if len(nested.RMsg) > 0 {
		for _, rm := range nested.RMsg {
			mID := rm.GMsgID
			if mID.IsEmpty() {
				mID = wire.MsgID
			}
			cID := rm.CMsgID.String()
			if cID == "" {
				cID = wire.CliMsgID.String()
			}
			if mID.IsEmpty() && cID == "" {
				continue
			}
			targets = append(targets, reactTarget{msgID: mID, cliID: cID})
		}
	} else if !wire.MsgID.IsEmpty() || !wire.CliMsgID.IsEmpty() {
		targets = append(targets, reactTarget{
			msgID: wire.MsgID,
			cliID: wire.CliMsgID.String(),
		})
	}
	if len(targets) == 0 {
		return false
	}
	if icon == "" && !hasRType {
		return false
	}

	var ts time.Time
	if ms := parseWireInt64(wire.TS); ms > 0 {
		if ms < 1_000_000_000_000 {
			ms *= 1000
		}
		ts = time.UnixMilli(ms)
	}
	senderID := wire.UIDFrom
	isSelf := senderID == "0" || senderID == c.SelfID()
	if senderID == "0" {
		senderID = c.SelfID()
	}
	targetID := wire.IDTo
	isGroup = isGroup || wire.IsGroup == "1" || wire.IsGroup == "true" || !wire.GroupID.IsEmpty() || strings.HasPrefix(targetID.String(), "g")
	if !isGroup && targetID == "0" {
		targetID = c.SelfID()
	}
	groupID := wire.GroupID
	if isGroup && groupID.IsEmpty() {
		groupID = targetID.WithGroupPrefix()
	}
	reactClientID := wire.CliMsgID.String()
	rawCopy := append(json.RawMessage(nil), raw...)
	for _, tgt := range targets {
		_ = c.Handle.Dispatch(ctx, event.Reaction{
			ActionID:      wire.ActionID,
			MsgID:         tgt.msgID,
			CliMsgID:      tgt.cliID,
			ReactMsgID:    wire.MsgID,
			ReactClientID: reactClientID,
			SenderID:      senderID,
			TargetID:      targetID,
			GroupID:       groupID,
			IsGroup:       isGroup || !groupID.IsEmpty(),
			IsSelf:        isSelf,
			Icon:          model.ReactionIcon(icon),
			RType:         rType,
			Timestamp:     ts,
			Raw:           append(json.RawMessage(nil), rawCopy...),
		})
	}
	return true
}

func (c *Client) dispatchReactionPayload(ctx context.Context, payload []byte, defaultGroup bool) bool {
	var batch struct {
		Reacts         []json.RawMessage `json:"reacts"`
		ReactGroups    []json.RawMessage `json:"reactGroups"`
		Reactions      []json.RawMessage `json:"reactions"`
		Clears         []json.RawMessage `json:"clearUnreads"`
		ClearReactions []json.RawMessage `json:"clearUnreadsReact"`
	}
	if json.Unmarshal(payload, &batch) != nil {
		return false
	}
	dispatched := false
	for _, list := range [][]json.RawMessage{batch.Clears, batch.ClearReactions} {
		for _, item := range list {
			if v, ok := event.DecodeReactionRead(item); ok {
				_ = c.Handle.Dispatch(ctx, v)
				dispatched = true
			}
		}
	}
	for _, list := range [][]json.RawMessage{batch.Reacts, batch.Reactions} {
		for _, item := range list {
			if c.dispatchReactionItem(ctx, item, defaultGroup) {
				dispatched = true
			}
		}
	}
	for _, item := range batch.ReactGroups {
		if c.dispatchReactionItem(ctx, item, true) {
			dispatched = true
		}
	}
	if dispatched {
		return true
	}
	return c.dispatchReactionItem(ctx, payload, defaultGroup)
}

func (c *Client) dispatchVoipControlItem(ctx context.Context, frame ws.Frame, act string, actType string, rawData json.RawMessage) bool {
	if actType != "voip" {
		return false
	}
	parsedData := rawData
	var dataStr string
	if len(rawData) > 0 && json.Unmarshal(rawData, &dataStr) == nil {
		trimmed := strings.TrimSpace(dataStr)
		if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
			parsedData = json.RawMessage(trimmed)
		}
	}
	ctrlObj, err := json.Marshal(map[string]any{
		"act":      act,
		"act_type": actType,
		"data":     parsedData,
	})
	if err != nil {
		return false
	}
	var fields struct {
		CallID   int64    `json:"callId"`
		CallerID model.ID `json:"callerId"`
		CalleeID model.ID `json:"calleeId"`
		GroupID  model.ID `json:"groupId"`
	}
	_ = json.Unmarshal(parsedData, &fields)
	_ = c.Handle.Dispatch(ctx, event.CallSignal{
		Cmd:      int(frame.Cmd),
		SubCmd:   int(frame.SubCmd),
		Action:   act,
		ActType:  actType,
		CallID:   fields.CallID,
		CallerID: fields.CallerID,
		CalleeID: fields.CalleeID,
		GroupID:  fields.GroupID,
		Data:     append(json.RawMessage(nil), parsedData...),
		Raw:      json.RawMessage(ctrlObj),
	})
	return true
}

func (c *Client) recordAsyncCtrlItem(actType string, fileID model.ID, rawData json.RawMessage) {
	switch actType {
	case "video_done", "file_done", "voice_aac_success", "photo_success":
	default:
		return
	}
	parsedData := rawData
	var dataStr string
	if len(rawData) > 0 && json.Unmarshal(rawData, &dataStr) == nil {
		trimmed := strings.TrimSpace(dataStr)
		if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
			parsedData = json.RawMessage(trimmed)
		}
	}
	if fileID.IsEmpty() {
		var info struct {
			ID model.ID `json:"fileId"`
		}
		if json.Unmarshal(parsedData, &info) != nil || info.ID.IsEmpty() {
			return
		}
		fileID = info.ID
	}
	// A thumbnail can arrive before the full photo or video is ready.
	u := fieldString(parsedData, "url", "fileUrl", "aac", "amr", "hd", "org", "hdUrl", "normalUrl")
	if u == "" && actType == "voice_aac_success" {
		u = fieldString(parsedData, "2", "1")
	}
	if u != "" {
		merged, err := json.Marshal(map[string]any{
			"fileId":    fileID.String(),
			"url":       u,
			"fileUrl":   u,
			"aac":       fieldString(parsedData, "aac", "2", "url"),
			"amr":       fieldString(parsedData, "amr", "1", "url"),
			"hdUrl":     fieldString(parsedData, "hd", "hdUrl", "org"),
			"normalUrl": fieldString(parsedData, "org", "normalUrl", "hd"),
			"thumbUrl":  fieldString(parsedData, "thumb", "thumbUrl", "org"),
		})
		if err == nil {
			c.uploads.complete(fileID.String(), merged)
		}
	}
}

type controlContentItem struct {
	TS         json.RawMessage `json:"ts"`
	Act        string          `json:"act"`
	ActType    string          `json:"act_type"`
	ActTypeAlt string          `json:"actType"`
	FileID     model.ID        `json:"fileId"`
	Data       json.RawMessage `json:"data"`
	RawItem    json.RawMessage `json:"-"`
}

func (c controlContentItem) resolvedActType() string {
	if c.ActType != "" {
		return c.ActType
	}
	return c.ActTypeAlt
}

func unwrapJSONObjectString(raw json.RawMessage) json.RawMessage {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil
	}
	if trimmed[0] == '"' {
		var text string
		if json.Unmarshal(trimmed, &text) == nil {
			inner := bytes.TrimSpace([]byte(text))
			if strings.HasPrefix(string(inner), "{") || strings.HasPrefix(string(inner), "[") {
				return append(json.RawMessage(nil), inner...)
			}
		}
	}
	return append(json.RawMessage(nil), trimmed...)
}

func decodeControlContent(raw json.RawMessage) (controlContentItem, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return controlContentItem{}, false
	}
	if trimmed[0] == '"' {
		var text string
		if json.Unmarshal(trimmed, &text) != nil {
			return controlContentItem{}, false
		}
		trimmed = bytes.TrimSpace([]byte(text))
	}
	var item controlContentItem
	if json.Unmarshal(trimmed, &item) != nil {
		return controlContentItem{}, false
	}
	item.ActType = item.resolvedActType()
	item.RawItem = append(json.RawMessage(nil), trimmed...)
	return item, true
}

func (c *Client) dispatchControlsPayload(ctx context.Context, frame ws.Frame, payload []byte) bool {
	var batch struct {
		TS       json.RawMessage   `json:"ts"`
		Controls []json.RawMessage `json:"controls"`
		Act      string            `json:"act"`
		ActType  string            `json:"act_type"`
		ActAlt   string            `json:"actType"`
		FileID   model.ID          `json:"fileId"`
		Data     json.RawMessage   `json:"data"`
	}
	if err := json.Unmarshal(payload, &batch); err != nil {
		return false
	}
	dispatched := false
	for _, rawEntry := range batch.Controls {
		var wrapper struct {
			TS      json.RawMessage `json:"ts"`
			Content json.RawMessage `json:"content"`
		}
		var content controlContentItem
		var ok bool
		if json.Unmarshal(rawEntry, &wrapper) == nil && len(bytes.TrimSpace(wrapper.Content)) > 0 {
			content, ok = decodeControlContent(wrapper.Content)
		} else {
			content, ok = decodeControlContent(rawEntry)
		}
		if !ok {
			continue
		}
		itemData := content.Data
		if len(bytes.TrimSpace(itemData)) == 0 || bytes.Equal(bytes.TrimSpace(itemData), []byte("null")) {
			itemData = content.RawItem
		}
		c.recordAsyncCtrlItem(content.ActType, content.FileID, itemData)
		ts := parseWireInt64(content.TS)
		if ts == 0 {
			ts = parseWireInt64(wrapper.TS)
		}
		if c.dispatchControlItem(ctx, frame, content.Act, content.ActType, itemData, payload, ts) {
			dispatched = true
		}
	}
	topActType := batch.ActType
	if topActType == "" {
		topActType = batch.ActAlt
	}
	topData := batch.Data
	if (len(bytes.TrimSpace(topData)) == 0 || bytes.Equal(bytes.TrimSpace(topData), []byte("null"))) &&
		(batch.Act != "" || topActType != "") {
		topData = payload
	}
	c.recordAsyncCtrlItem(topActType, batch.FileID, topData)
	if c.dispatchControlItem(ctx, frame, batch.Act, topActType, topData, payload, parseWireInt64(batch.TS)) {
		dispatched = true
	}
	return dispatched
}

func isSyncTransferControl(actType string, act string) bool {
	switch actType {
	case "backup_pc2mb", "syncmsgmb", "transfer_msg", "transfer_sync2":
		return true
	}
	switch act {
	case "transfer_error", "transfer_sync2_error", "sync_error",
		"syncmsg_info", "upload_batch", "transfer_status":
		return true
	}
	if actType == "transfer" && (strings.HasPrefix(act, "transfer_") || strings.HasPrefix(act, "sync_")) {
		return true
	}
	return false
}

func (c *Client) dispatchControlItem(ctx context.Context, frame ws.Frame, act string, actType string, rawData json.RawMessage, payload []byte, timestampMS int64) bool {
	if actType == "voip" {
		return c.dispatchVoipControlItem(ctx, frame, act, actType, rawData)
	}
	if act == "" && actType == "" {
		return false
	}
	parsedData := unwrapJSONObjectString(rawData)
	raw := append(json.RawMessage(nil), payload...)
	dataCopy := append(json.RawMessage(nil), parsedData...)
	if isSyncTransferControl(actType, act) {
		_ = c.Handle.Dispatch(ctx, event.SyncState{
			TimestampMS: timestampMS,
			Cmd:         frame.Cmd,
			SubCmd:      frame.SubCmd,
			Action:      act,
			ActType:     actType,
			Data:        dataCopy,
			Raw:         raw,
		})
		_ = c.Handle.Dispatch(ctx, event.ControlEvent{
			Cmd:     frame.Cmd,
			SubCmd:  frame.SubCmd,
			Action:  act,
			ActType: actType,
			Data:    dataCopy,
			Raw:     raw,
		})
		return true
	}
	switch actType {
	case "voice2text", "translate", "mute", "conv_settings", "my_settings",
		"pinned_convers", "label_convers", "hidden_chat", "archived_chat",
		"mark_unread", "quick_message", "prod_catalog", "auto_reply", "transfer":
		_ = c.Handle.Dispatch(ctx, event.ControlEvent{
			Cmd:     frame.Cmd,
			SubCmd:  frame.SubCmd,
			Action:  act,
			ActType: actType,
			Data:    dataCopy,
			Raw:     raw,
		})
		return true
	}
	var item struct {
		UID        model.ID `json:"uid"`
		From       model.ID `json:"fromUid"`
		GroupID    model.ID `json:"groupId"`
		GroupIDAlt model.ID `json:"group_id"`
		PollID     model.ID `json:"pollId"`
		TopicID    model.ID `json:"topicId"`
		ActorID    model.ID `json:"actorId"`
	}
	if json.Unmarshal(parsedData, &item) != nil {
		_ = c.Handle.Dispatch(ctx, event.ControlEvent{
			Cmd:     frame.Cmd,
			SubCmd:  frame.SubCmd,
			Action:  act,
			ActType: actType,
			Data:    dataCopy,
			Raw:     raw,
		})
		return true
	}
	isGroupControl := actType == "group" || actType == "group_event" || actType == "gr"
	// The desktop group worker accepts groupId or group_id. Scope the
	// alternate spelling to group notifications, not unrelated controls.
	if isGroupControl && item.GroupID.IsEmpty() {
		item.GroupID = item.GroupIDAlt
	}
	switch {
	case act == "typing" || act == "gtyping":
		var ev event.Typing
		if json.Unmarshal(parsedData, &ev) != nil || ev.UID.IsEmpty() {
			return false
		}
		if ev.GroupID.IsEmpty() {
			ev.GroupID = item.GroupID
		}
		ev.Action, ev.IsGroup, ev.Raw = act, act == "gtyping" || !ev.GroupID.IsEmpty(), raw
		_ = c.Handle.Dispatch(ctx, ev)
	case !item.PollID.IsEmpty():
		id, err := item.PollID.Int64()
		if err != nil || id == 0 {
			return false
		}
		var ev event.PollUpdate
		_ = json.Unmarshal(parsedData, &ev)
		ev.Action, ev.PollID, ev.GroupID, ev.ActorID, ev.Raw = act, id, item.GroupID, item.ActorID, raw
		_ = c.Handle.Dispatch(ctx, ev)
	case act == "pin_create" || act == "pin_unpin" || act == "pin_reorder" || act == "pin_force_sync":
		// Friend board notifications may only carry conversationId(s).
		// Pass the individual control, never other items in the same batch.
		if len(dataCopy) == 0 || !json.Valid(dataCopy) {
			return false
		}
		_ = c.Handle.Dispatch(ctx, event.BoardUpdate{
			Action: act, GroupID: item.GroupID, TopicID: item.TopicID, ActorID: item.ActorID, Raw: dataCopy,
		})
	case !item.TopicID.IsEmpty() || actType == "board":
		var ev event.BoardUpdate
		if json.Unmarshal(parsedData, &ev) != nil {
			return false
		}
		ev.Action, ev.Raw = act, raw
		_ = c.Handle.Dispatch(ctx, ev)
	case actType == "fr" || act == "req" || act == "undo_req" || act == "accept" || act == "reject" || (item.GroupID.IsEmpty() && !item.UID.IsEmpty()):
		var ev event.FriendControl
		if json.Unmarshal(parsedData, &ev) != nil {
			return false
		}
		if ev.UID.IsEmpty() {
			ev.UID = item.From
		}
		if ev.UID.IsEmpty() {
			return false
		}
		ev.Action, ev.Type, ev.Raw = act, event.FriendEventType(act), raw
		_ = c.Handle.Dispatch(ctx, ev)
	case !item.GroupID.IsEmpty():
		// In this control, data.type can be the numeric group type. The
		// action to dispatch is on the envelope, independently of that type.
		var wire struct {
			event.GroupControl
			Type  json.RawMessage `json:"type"`
			Time  json.RawMessage `json:"time"`
			Stamp json.RawMessage `json:"timestamp"`
		}
		if json.Unmarshal(parsedData, &wire) != nil {
			return false
		}
		ev := wire.GroupControl
		ev.GroupID = item.GroupID
		ev.SubType, ev.Raw = act, raw
		if len(wire.Type) > 0 && wire.Type[0] == '"' {
			_ = json.Unmarshal(wire.Type, &ev.Type)
		}
		if ev.Type == "" || act != "" && isGroupControl {
			ev.Type = event.GroupEventType(act)
		}
		if act == "force" && actType == "update_setting" {
			ev.Type = event.GroupSettingUpdate
		}
		if ms := parseWireInt64(wire.Time); ms > 0 {
			ev.Timestamp = time.UnixMilli(ms)
		} else if ms := parseWireInt64(wire.Stamp); ms > 0 {
			ev.Timestamp = time.UnixMilli(ms)
		} else if json.Unmarshal(wire.Stamp, &ev.Timestamp) != nil && timestampMS > 0 {
			ev.Timestamp = time.UnixMilli(timestampMS)
		}
		_ = c.Handle.Dispatch(ctx, ev)
	default:
		_ = c.Handle.Dispatch(ctx, event.ControlEvent{
			Cmd:     frame.Cmd,
			SubCmd:  frame.SubCmd,
			Action:  act,
			ActType: actType,
			Data:    dataCopy,
			Raw:     raw,
		})
	}
	return true
}

func (c *Client) handleControlFrame(frame ws.Frame, payload []byte) {
	ctx := c.currentEventContext()
	switch frame.Cmd {
	case 612, 613:
		c.dispatchReactionPayload(ctx, payload, false)
	case ws.CmdOfflineReactOneOne:
		c.dispatchReactionPayload(ctx, payload, false)
		c.dispatchControlsPayload(ctx, frame, payload)
	case ws.CmdOfflineReactGroup:
		c.dispatchReactionPayload(ctx, payload, true)
		c.dispatchControlsPayload(ctx, frame, payload)
	case ws.CmdOfflineVoIP:
		if !c.dispatchControlsPayload(ctx, frame, payload) {
			var call event.CallSignal
			if json.Unmarshal(payload, &call) == nil && (call.CallID != 0 || call.Action != "" || call.ActType != "" || !call.CallerID.IsEmpty() || !call.CalleeID.IsEmpty()) {
				call.Cmd, call.SubCmd = int(frame.Cmd), int(frame.SubCmd)
				call.Raw = append(json.RawMessage(nil), payload...)
				_ = c.Handle.Dispatch(ctx, call)
			}
		}
	case 600, 601, 602, ws.CmdOfflineControl:
		c.dispatchReactionPayload(ctx, payload, false)
		c.dispatchControlsPayload(ctx, frame, payload)
	}
	c.processOfflineQueueMeta(frame, payload, frame.Cmd == ws.CmdOfflineReactGroup)
}

func (c *Client) handleQueueDeliveries(group bool, payload []byte) {
	var response struct {
		Delivereds []json.RawMessage `json:"delivereds"`
		Data       []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(payload, &response); err != nil {
		return
	}
	items := response.Delivereds
	if len(items) == 0 {
		items = response.Data
	}
	if len(items) == 0 {
		return
	}
	data := make([]any, len(items))
	for i, v := range items {
		data[i] = v
	}
	c.ackQueue(group, data)
}

func (c *Client) handleHasMessage(payload []byte) {
	var request struct {
		QueueID json.RawMessage   `json:"queueId"`
		IDs     []json.RawMessage `json:"ids"`
		LastID  model.ID          `json:"lastId"`
	}
	if err := json.Unmarshal(payload, &request); err != nil {
		_ = c.Handle.Dispatch(c.currentEventContext(), err)
		return
	}
	if len(request.IDs) == 0 {
		return
	}
	lastID := request.LastID
	if !isValidActionID(lastID) {
		var qid struct {
			Cmd    uint16 `json:"cmd"`
			SubCmd uint8  `json:"subCmd"`
		}
		if json.Unmarshal(request.QueueID, &qid) == nil && qid.Cmd != 0 {
			lastID = c.queueCursors.loadForRequest(FormatQueueKey(qid.Cmd, qid.SubCmd)).LastActionID
		}
	}
	c.sendSocket(ws.CmdGetMessage, 0, map[string]any{
		"queueId": request.QueueID,
		"ids":     request.IDs,
		"lastId":  lastID,
		"reqId":   newRequestID(),
	})
}

func (c *Client) requestOffline(cmd uint16, subCmd uint8, first bool, lastID model.ID, preIDs []model.ID) {
	if !isValidActionID(lastID) {
		lastID = model.ID("1")
	}
	if preIDs == nil {
		preIDs = []model.ID{}
	}
	c.sendSocket(cmd, subCmd, map[string]any{
		"first":  first,
		"reqId":  newRequestID(),
		"lastId": lastID,
		"preIds": preIDs,
	})
}

func (c *Client) sendSocket(cmd uint16, subCmd uint8, data any) {
	c.mu.RLock()
	hook := c.sendSocketHook
	conn := c.socket
	c.mu.RUnlock()
	if hook != nil {
		hook(cmd, subCmd, data)
		return
	}
	if conn == nil {
		return
	}
	ctx, cancel := context.WithTimeout(c.currentEventContext(), 10*time.Second)
	defer cancel()
	if err := conn.Send(ctx, cmd, subCmd, data); err != nil {
		c.logger.Debug("WebSocket send failed", "cmd", cmd, "error", err)
		_ = c.Handle.Dispatch(c.currentEventContext(), err)
	}
}

func (c *Client) ackQueue(group bool, data []any) {
	if !c.config.AutoAckQueue || len(data) == 0 {
		return
	}
	cmd := ws.CmdAckOneOne
	if group {
		cmd = ws.CmdAckGroup
	}
	for start := 0; start < len(data); start += 5 {
		end := start + 5
		if end > len(data) {
			end = len(data)
		}
		c.sendSocket(cmd, 0, map[string]any{"data": map[string]any{"delivereds": data[start:end]}, "reqId": newRequestID()})
	}
}

func (c *Client) unwrapSocketPayload(payload []byte) []byte {
	for depth := 0; depth < 2; depth++ {
		var wrapper struct {
			Act      string          `json:"act"`
			ActType  string          `json:"act_type"`
			Controls json.RawMessage `json:"controls"`
			Data     json.RawMessage `json:"data"`
		}
		if json.Unmarshal(payload, &wrapper) != nil || wrapper.Act != "" || wrapper.ActType != "" || len(wrapper.Controls) > 0 || len(wrapper.Data) == 0 {
			break
		}
		trimmedData := bytes.TrimSpace(wrapper.Data)
		if len(trimmedData) == 0 || (trimmedData[0] != '{' && trimmedData[0] != '"') {
			break
		}
		decoded, err := c.http.DecodeSessionData(trimmedData)
		if err != nil || len(decoded) == 0 {
			break
		}
		payload = decoded
	}
	return payload
}
