package zalo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
		URL:        endpoint,
		HTTPClient: c.http.HTTPClient(),
		Jar:        c.jar,
		OnConnected: func(endpoint string, reconnected bool) {
			_ = c.Handle.Dispatch(c.currentEventContext(), event.Connected{Endpoint: endpoint, Reconnected: reconnected})
		},
		OnDisconnected: func(code int, err error, willRetry bool) {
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
	switch frame.Cmd {
	case ws.CmdAuthen:
		var authData struct {
			ErrorCode int `json:"error_code"`
			Data      struct {
				QCmds []struct {
					Cmd    uint16     `json:"cmd"`
					SubCmd uint8      `json:"subCmd"`
					LastID model.ID   `json:"lastId"`
					PreIDs []model.ID `json:"preIds"`
				} `json:"qCmds"`
				CtrlQCmds []json.RawMessage `json:"ctrl_qCmds"`
			} `json:"data"`
		}
		if err := json.Unmarshal(payload, &authData); err != nil {
			_ = c.Handle.Dispatch(ctx, err)
			return
		}
		if c.config.SkipOldMessages {
			return
		}
		queues := authData.Data.QCmds
			if len(authData.Data.CtrlQCmds) > 0 {
				for _, rawQueue := range authData.Data.CtrlQCmds {
					var queue struct {
						Cmd    uint16     `json:"cmd"`
						SubCmd uint8      `json:"subCmd"`
						LastID model.ID   `json:"lastId"`
						PreIDs []model.ID `json:"preIds"`
					}
					if err := json.Unmarshal(rawQueue, &queue); err != nil {
						_ = c.Handle.Dispatch(ctx, err)
						continue
					}
					queues = append(queues, queue)
				}
			}
		for _, queue := range queues {
			c.requestOffline(queue.Cmd, queue.SubCmd, queue.LastID, queue.PreIDs)
		}
		return
	case ws.CmdPushOneOne, ws.CmdPushGroup, ws.CmdPushMissMessage, 516, 517, 518, 519, 551, 552, ws.CmdGetMessage:
		c.handlePushPayload(frame.Cmd, c.unwrapSocketPayload(payload))
		return
	case ws.CmdHasMessage:
		c.handleHasMessage(c.unwrapSocketPayload(payload))
		return
	case 502, 504, 522, 524:
		c.handleStatusFrame(frame, c.unwrapSocketPayload(payload))
		return
	case ws.CmdAckOneOne, ws.CmdAckGroup:
		c.handleQueueDeliveries(frame.Cmd == ws.CmdAckGroup, c.unwrapSocketPayload(payload))
		return
	case 3000:
		_ = c.Handle.Dispatch(ctx, &APIError{ErrorCode: 3000, Message: "maximum WebSocket connections"})
		return
	case 600, 601, 602, 603, 604, 612, 613, 614:
		c.handleControlFrame(frame, c.unwrapSocketPayload(payload))
		return
	case 620, 621, 623:
		_ = c.Handle.Dispatch(ctx, event.CloudUpdate{Cmd: frame.Cmd, SubCmd: frame.SubCmd, Raw: append(json.RawMessage(nil), payload...)})
		return
	case 590, 591, 592, 630, 631, 632, 633, 634:
		_ = c.Handle.Dispatch(ctx, event.SyncState{Cmd: frame.Cmd, SubCmd: frame.SubCmd, Raw: append(json.RawMessage(nil), payload...)})
		return
	case 540, 541, 542, 543, 544, 545, 546, 547, 548, 549, 550, 553, 554, 559, 560, 561, 562, 563, 564, 580, 581, 582:
		_ = c.Handle.Dispatch(ctx, event.E2EESignal{Cmd: frame.Cmd, SubCmd: frame.SubCmd, Raw: append(json.RawMessage(nil), payload...)})
		return
	}
	_ = c.Handle.Dispatch(ctx, event.RawFrame{Version: frame.Version, Cmd: frame.Cmd, SubCmd: frame.SubCmd, Payload: append(json.RawMessage(nil), payload...)})
}

func (c *Client) handlePushPayload(cmd uint16, payload []byte) {
	var batch struct {
		Msgs         []json.RawMessage `json:"msgs"`
		AllMsgs      []json.RawMessage `json:"allmsgs"`
		GroupMsgs    []json.RawMessage `json:"groupMsgs"`
		PageMsgs     []json.RawMessage `json:"pageMsgs"`
		Seens        []json.RawMessage `json:"seens"`
		Delivereds   []json.RawMessage `json:"delivereds"`
		GroupSeens   []json.RawMessage `json:"groupSeens"`
		ClearUnreads []json.RawMessage `json:"clearUnreads"`
		QueueStatus  map[string]struct {
			Evict int               `json:"evict"`
			IDs   []json.RawMessage `json:"ids"`
		} `json:"queueStatus"`
	}
	if err := json.Unmarshal(payload, &batch); err != nil {
		_ = c.Handle.Dispatch(c.currentEventContext(), err)
		return
	}
	isGroup := cmd == ws.CmdPushGroup || cmd == 517 || cmd == 519 || cmd == 552
	messages := append([]json.RawMessage(nil), batch.Msgs...)
	messages = append(messages, batch.AllMsgs...)
	messages = append(messages, batch.GroupMsgs...)
	messages = append(messages, batch.PageMsgs...)
	for _, raw := range messages {
		var msg model.Message
		if err := json.Unmarshal(raw, &msg); err != nil {
			_ = c.Handle.Dispatch(c.currentEventContext(), err)
			continue
		}
		msg.IsGroup = isGroup || msg.IsGroup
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
			cliID := undoContent.CliMsgID.String()
			if cliID == "" {
				cliID = msg.CliMsgID
			}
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
			_ = c.Handle.Dispatch(c.currentEventContext(), event.GroupMessage{Message: msg, GroupID: groupID, IsSelf: isSelf})
		} else {
			_ = c.Handle.Dispatch(c.currentEventContext(), event.Message{Message: msg, IsSelf: isSelf})
		}
	}
	for queueName, status := range batch.QueueStatus {
		if status.Evict != 1 || len(status.IDs) == 0 {
			continue
		}
		group := strings.HasPrefix(queueName, "g") || strings.Contains(queueName, "_521") || strings.Contains(queueName, "_519")
		ackData := make([]any, 0, len(status.IDs))
		for _, rawID := range status.IDs {
			var obj struct {
				ActionID model.ID `json:"actionId"`
				MsgID    model.ID `json:"msgId"`
			}
			if json.Unmarshal(rawID, &obj) == nil && (!obj.ActionID.IsEmpty() || !obj.MsgID.IsEmpty()) {
				ackData = append(ackData, map[string]any{"actionId": obj.ActionID, "msgId": obj.MsgID})
				continue
			}
			var id model.ID
			if json.Unmarshal(rawID, &id) == nil && !id.IsEmpty() {
				ackData = append(ackData, id)
			}
		}
		if len(ackData) > 0 {
			c.ackQueue(group, ackData)
		}
	}
	for _, raw := range batch.Seens {
		c.dispatchReadEvent(raw, false, true)
	}
	for _, raw := range batch.Delivereds {
		c.dispatchReadEvent(raw, false, false)
	}
	for _, raw := range batch.GroupSeens {
		c.dispatchReadEvent(raw, true, true)
	}
	for _, raw := range batch.ClearUnreads {
		var item struct {
			ConvID  model.ID `json:"convId"`
			GroupID model.ID `json:"groupId"`
			IsGroup bool     `json:"isGroup"`
		}
		if json.Unmarshal(raw, &item) == nil {
			convID := item.ConvID
			if convID.IsEmpty() {
				convID = item.GroupID
			}
			_ = c.Handle.Dispatch(c.currentEventContext(), event.ClearUnread{ConvID: convID, IsGroup: item.IsGroup || !item.GroupID.IsEmpty(), Raw: append(json.RawMessage(nil), raw...)})
		}
	}
}

func (c *Client) dispatchReadEvent(raw json.RawMessage, group bool, seen bool) {
	var item struct {
		MsgID         model.ID   `json:"msgId"`
		CliMsgID      string     `json:"cliMsgId"`
		ConvID        model.ID   `json:"convId"`
		GroupID       model.ID   `json:"groupId"`
		UIDs          []model.ID `json:"seenUids"`
		DeliveredUIDs []model.ID `json:"deliveredUids"`
	}
	if err := json.Unmarshal(raw, &item); err != nil {
		return
	}
	convID := item.ConvID
	if convID.IsEmpty() {
		convID = item.GroupID
	}
	if seen {
		_ = c.Handle.Dispatch(c.currentEventContext(), event.Seen{MsgID: item.MsgID, CliMsgID: item.CliMsgID, ConvID: convID, IsGroup: group, SeenUIDs: item.UIDs, Raw: append(json.RawMessage(nil), raw...)})
		return
	}
	_ = c.Handle.Dispatch(c.currentEventContext(), event.Delivered{MsgID: item.MsgID, CliMsgID: item.CliMsgID, ConvID: convID, IsGroup: group, DeliveredUIDs: item.DeliveredUIDs, Raw: append(json.RawMessage(nil), raw...)})
}

func (c *Client) handleStatusFrame(frame ws.Frame, payload []byte) {
	var status struct {
		Seens        []json.RawMessage `json:"seens"`
		Delivereds   []json.RawMessage `json:"delivereds"`
		GroupSeens   []json.RawMessage `json:"groupSeens"`
		ClearUnreads []json.RawMessage `json:"clearUnreads"`
	}
	if err := json.Unmarshal(payload, &status); err != nil {
		_ = c.Handle.Dispatch(c.currentEventContext(), err)
		return
	}
	group := frame.Cmd == 522 || frame.Cmd == 524
	for _, item := range status.Seens {
		c.dispatchReadEvent(item, group, true)
	}
	for _, item := range status.Delivereds {
		c.dispatchReadEvent(item, group, false)
	}
	for _, item := range status.GroupSeens {
		c.dispatchReadEvent(item, true, true)
	}
	for _, raw := range status.ClearUnreads {
		var item struct {
			ConvID  model.ID `json:"convId"`
			GroupID model.ID `json:"groupId"`
		}
		if json.Unmarshal(raw, &item) == nil {
			convID := item.ConvID
			if convID.IsEmpty() {
				convID = item.GroupID
			}
			_ = c.Handle.Dispatch(c.currentEventContext(), event.ClearUnread{ConvID: convID, IsGroup: group || !item.GroupID.IsEmpty(), Raw: append(json.RawMessage(nil), raw...)})
		}
	}
}

func (c *Client) dispatchReactionItem(ctx context.Context, raw json.RawMessage, isGroup bool) bool {
	var wire struct {
		ActionID model.ID        `json:"actionId"`
		MsgID    model.ID        `json:"msgId"`
		CliMsgID model.ID        `json:"cliMsgId"`
		UIDFrom  model.ID        `json:"uidFrom"`
		IDTo     model.ID        `json:"idTo"`
		GroupID  model.ID        `json:"groupId"`
		RIcon    string          `json:"rIcon"`
		RType    int             `json:"rType"`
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
		RType int    `json:"rType"`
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
	rType := wire.RType
	if icon == "" {
		icon = nested.RIcon
		rType = nested.RType
	}
	msgID := wire.MsgID
	cliID := wire.CliMsgID.String()
	if len(nested.RMsg) > 0 {
		if !nested.RMsg[0].GMsgID.IsEmpty() {
			msgID = nested.RMsg[0].GMsgID
		}
		if !nested.RMsg[0].CMsgID.IsEmpty() {
			cliID = nested.RMsg[0].CMsgID.String()
		}
	}
	if msgID.IsEmpty() && icon == "" {
		return false
	}
	senderID := wire.UIDFrom
	isSelf := senderID == "0" || senderID == c.SelfID()
	if senderID == "0" {
		senderID = c.SelfID()
	}
	targetID := wire.IDTo
	if !isGroup && targetID == "0" {
		targetID = c.SelfID()
	}
	groupID := wire.GroupID
	if isGroup && groupID.IsEmpty() {
		groupID = targetID.WithGroupPrefix()
	}
	_ = c.Handle.Dispatch(ctx, event.Reaction{
		ActionID: wire.ActionID,
		MsgID:    msgID,
		CliMsgID: cliID,
		SenderID: senderID,
		TargetID: targetID,
		GroupID:  groupID,
		IsGroup:  isGroup || !groupID.IsEmpty(),
		IsSelf:   isSelf,
		Icon:     model.ReactionIcon(icon),
		RType:    rType,
		Raw:      append(json.RawMessage(nil), raw...),
	})
	return true
}

func (c *Client) dispatchReactionPayload(ctx context.Context, payload []byte, defaultGroup bool) bool {
	var batch struct {
		Reacts      []json.RawMessage `json:"reacts"`
		ReactGroups []json.RawMessage `json:"reactGroups"`
	}
	if json.Unmarshal(payload, &batch) == nil && (len(batch.Reacts) > 0 || len(batch.ReactGroups) > 0) {
		dispatched := false
		for _, item := range batch.Reacts {
			if c.dispatchReactionItem(ctx, item, false) {
				dispatched = true
			}
		}
		for _, item := range batch.ReactGroups {
			if c.dispatchReactionItem(ctx, item, true) {
				dispatched = true
			}
		}
		return dispatched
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
	if fileID.IsEmpty() {
		return
	}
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
	u := fieldString(parsedData, "url", "fileUrl", "aac", "amr", "hd", "org", "thumb")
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
			c.asyncFiles.Store(fileID.String(), json.RawMessage(merged))
		}
	}
}

func (c *Client) dispatchControlsPayload(ctx context.Context, frame ws.Frame, payload []byte) bool {
	var batch struct {
		Controls []struct {
			Content struct {
				Act     string          `json:"act"`
				ActType string          `json:"act_type"`
				FileID  model.ID        `json:"fileId"`
				Data    json.RawMessage `json:"data"`
			} `json:"content"`
		} `json:"controls"`
		Act     string          `json:"act"`
		ActType string          `json:"act_type"`
		FileID  model.ID        `json:"fileId"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(payload, &batch); err != nil {
		return false
	}
	dispatched := false
	for _, item := range batch.Controls {
		c.recordAsyncCtrlItem(item.Content.ActType, item.Content.FileID, item.Content.Data)
		if c.dispatchControlItem(ctx, frame, item.Content.Act, item.Content.ActType, item.Content.Data, payload) {
			dispatched = true
		}
	}
	c.recordAsyncCtrlItem(batch.ActType, batch.FileID, batch.Data)
	if c.dispatchControlItem(ctx, frame, batch.Act, batch.ActType, batch.Data, payload) {
		dispatched = true
	}
	return dispatched
}

func (c *Client) dispatchControlItem(ctx context.Context, frame ws.Frame, act string, actType string, rawData json.RawMessage, payload []byte) bool {
	if actType == "voip" {
		return c.dispatchVoipControlItem(ctx, frame, act, actType, rawData)
	}
	if actType == "fr" || act == "req" || act == "undo_req" || act == "accept" || act == "reject" {
		parsedData := rawData
		var dataStr string
		if len(rawData) > 0 && json.Unmarshal(rawData, &dataStr) == nil {
			trimmed := strings.TrimSpace(dataStr)
			if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
				parsedData = json.RawMessage(trimmed)
			}
		}
		var friend event.FriendControl
		if len(parsedData) > 0 && json.Unmarshal(parsedData, &friend) == nil {
			if friend.UID.IsEmpty() {
				var ids struct {
					FromUID model.ID `json:"fromUid"`
					ToUID   model.ID `json:"toUid"`
					UID     model.ID `json:"uid"`
				}
				_ = json.Unmarshal(parsedData, &ids)
				if !ids.FromUID.IsEmpty() {
					friend.UID = ids.FromUID
				} else if !ids.UID.IsEmpty() {
					friend.UID = ids.UID
				}
			}
			if !friend.UID.IsEmpty() {
				friend.Action = act
				friend.Type = event.FriendEventType(act)
				friend.Raw = append(json.RawMessage(nil), payload...)
				_ = c.Handle.Dispatch(ctx, friend)
				return true
			}
		}
	}
	return false
}

func (c *Client) handleControlFrame(frame ws.Frame, payload []byte) {
	ctx := c.currentEventContext()
	switch frame.Cmd {
	case 612, 613:
		if c.dispatchReactionPayload(ctx, payload, frame.Cmd == 613) {
			return
		}
	case 604:
		var call event.CallSignal
		if json.Unmarshal(payload, &call) == nil {
			call.Cmd = int(frame.Cmd)
			call.SubCmd = int(frame.SubCmd)
			call.Raw = append(json.RawMessage(nil), payload...)
			_ = c.Handle.Dispatch(ctx, call)
			return
		}
	case 600, 601, 602:
		if c.dispatchReactionPayload(ctx, payload, frame.Cmd == 602) {
			return
		}
		if c.dispatchControlsPayload(ctx, frame, payload) {
			return
		}
		var control struct {
			Act  string          `json:"act"`
			Data json.RawMessage `json:"data"`
		}
		if json.Unmarshal(payload, &control) == nil {
			if control.Act == "typing" || control.Act == "gtyping" {
				var typing event.Typing
				if json.Unmarshal(control.Data, &typing) == nil && !typing.UID.IsEmpty() {
					typing.Action = control.Act
					typing.IsGroup = control.Act == "gtyping" || !typing.GroupID.IsEmpty()
					typing.Raw = append(json.RawMessage(nil), payload...)
					_ = c.Handle.Dispatch(ctx, typing)
					return
				}
			}
			var group event.GroupControl
			if json.Unmarshal(control.Data, &group) == nil && !group.GroupID.IsEmpty() {
				group.SubType = control.Act
				group.Raw = append(json.RawMessage(nil), payload...)
				_ = c.Handle.Dispatch(ctx, group)
				return
			}
			var poll event.PollUpdate
			if json.Unmarshal(control.Data, &poll) == nil && poll.PollID != 0 {
				poll.Action = control.Act
				poll.Raw = append(json.RawMessage(nil), payload...)
				_ = c.Handle.Dispatch(ctx, poll)
				return
			}
			var board event.BoardUpdate
			if json.Unmarshal(control.Data, &board) == nil && (!board.GroupID.IsEmpty() || !board.TopicID.IsEmpty()) {
				board.Action = control.Act
				board.Raw = append(json.RawMessage(nil), payload...)
				_ = c.Handle.Dispatch(ctx, board)
				return
			}
			var friend event.FriendControl
			if json.Unmarshal(control.Data, &friend) == nil && !friend.UID.IsEmpty() {
				friend.Action = control.Act
				friend.Raw = append(json.RawMessage(nil), payload...)
				_ = c.Handle.Dispatch(ctx, friend)
				return
			}
		}
	}
	_ = c.Handle.Dispatch(ctx, event.RawFrame{Version: frame.Version, Cmd: frame.Cmd, SubCmd: frame.SubCmd, Payload: append(json.RawMessage(nil), payload...)})
}

func (c *Client) handleQueueDeliveries(group bool, payload []byte) {
	var response struct {
		Delivereds []any `json:"delivereds"`
		Data       []any `json:"data"`
	}
	if err := json.Unmarshal(payload, &response); err != nil {
		_ = c.Handle.Dispatch(c.currentEventContext(), err)
		return
	}
	items := response.Delivereds
	if len(items) == 0 {
		items = response.Data
	}
	c.ackQueue(group, items)
}

func (c *Client) handleHasMessage(payload []byte) {
	var request struct {
		QueueID any               `json:"queueId"`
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
	c.sendSocket(ws.CmdGetMessage, 0, map[string]any{
		"queueId": request.QueueID,
		"ids":     request.IDs,
		"lastId":  request.LastID,
		"reqId":   newRequestID(),
	})
}

func (c *Client) requestOffline(cmd uint16, subCmd uint8, lastID model.ID, preIDs []model.ID) {
	if lastID.IsEmpty() {
		lastID = model.ID("1")
	}
	if preIDs == nil {
		preIDs = []model.ID{}
	}
	c.sendSocket(cmd, subCmd, map[string]any{
		"first":  true,
		"reqId":  newRequestID(),
		"lastId": lastID,
		"preIds": preIDs,
	})
}

func (c *Client) sendSocket(cmd uint16, subCmd uint8, data any) {
	c.mu.RLock()
	conn := c.socket
	c.mu.RUnlock()
	if conn == nil {
		return
	}
	if err := conn.Send(context.Background(), cmd, subCmd, data); err != nil {
		c.logger.Debug("WebSocket send failed", "cmd", cmd, "error", err)
		_ = c.Handle.Dispatch(c.currentEventContext(), err)
	}
}

func (c *Client) ackQueue(group bool, data []any) {
	if !c.config.AutoAckQueue || len(data) == 0 {
		return
	}
	cmd := uint16(ws.CmdOfflineAckOneOne)
	if group {
		cmd = ws.CmdOfflineAckGroup
	}
	for start := 0; start < len(data); start += 5 {
		end := start + 5
		if end > len(data) {
			end = len(data)
		}
		c.sendSocket(cmd, 0, map[string]any{"data": map[string]any{"delivereds": data[start:end]}, "reqId": newRequestID()})
	}
}

func newRequestID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

func (c *Client) unwrapSocketPayload(payload []byte) []byte {
	var wrapper struct {
		ErrorCode int             `json:"error_code"`
		Data      json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(payload, &wrapper); err == nil && len(wrapper.Data) > 0 {
		decoded, err := c.http.DecodeSessionData(wrapper.Data)
		if err == nil && len(decoded) > 0 {
			var inner struct {
				Data json.RawMessage `json:"data"`
			}
			if json.Unmarshal(decoded, &inner) == nil && len(inner.Data) > 0 && inner.Data[0] == '{' {
				return inner.Data
			}
			return decoded
		}
	}
	return payload
}
