package client

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/kami2k1/zalo-api/model"
)

// PinTextMessage creates a pinned message topic, visible to group members.
func (s *BoardService) PinTextMessage(ctx context.Context, groupID model.ID, m model.Message) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return nil, err
	}
	if m.MsgID.IsEmpty() || m.CliMsgID == "" || m.MsgType != model.MsgTypeText || m.Content == "" || m.UIDFrom.IsEmpty() {
		return nil, errors.New("zalo: missing original text message")
	}
	sender := m.UIDFrom
	if sender == "0" {
		sender = s.client.SelfID()
		if sender.IsEmpty() || sender == "0" {
			return nil, errors.New("zalo: original sender is unknown")
		}
	}
	params, err := json.Marshal(map[string]any{
		"global_msg_id": m.MsgID, "client_msg_id": m.CliMsgID, "senderUid": sender, "senderName": m.SenderName, "title": m.Content, "msg_type": m.MsgType.CliMsgType(),
	})
	if err != nil {
		return nil, err
	}
	return s.CreateTopicV2(ctx, map[string]any{"grid": groupID.StripGroupPrefix(), "type": 2, "color": -16777216, "emoji": "", "startTime": -1, "duration": -1, "params": string(params), "pinAct": 1, "repeat": 0, "src": 0, "imei": identityIMEI(s.client)})
}

// UnpinMessageTopic only targets the supplied message topic and board version.
func (s *BoardService) UnpinMessageTopic(ctx context.Context, groupID, topicID model.ID, version int64) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return nil, err
	}
	if topicID.IsEmpty() || version < 0 {
		return nil, errors.New("zalo: missing board topic or invalid version")
	}
	return s.UnpinV2(ctx, map[string]any{"grid": groupID.StripGroupPrefix(), "imei": identityIMEI(s.client), "boardVersion": version, "topic": map[string]any{"topicId": topicID, "topicType": 2}})
}

// PinDirectTextMessage creates a message topic on the versioned one-on-one board.
func (s *BoardService) PinDirectTextMessage(ctx context.Context, peer model.ID, m model.Message, version int64) (json.RawMessage, error) {
	if s == nil || s.client == nil || peer.IsEmpty() || version < 0 || m.MsgID.IsEmpty() || m.CliMsgID == "" || m.MsgType != model.MsgTypeText || m.Content == "" {
		return nil, errors.New("zalo: invalid direct message topic")
	}
	sender := m.UIDFrom
	if sender == "0" {
		sender = s.client.SelfID()
	}
	if sender.IsEmpty() || sender == "0" {
		return nil, errors.New("zalo: original sender is unknown")
	}
	params := map[string]any{"global_msg_id": m.MsgID, "client_msg_id": m.CliMsgID, "senderUid": sender, "senderName": m.SenderName, "title": m.Content, "msg_type": m.MsgType.CliMsgType()}
	topic := map[string]any{"type": 2, "color": -16777216, "emoji": "", "startTime": -1, "duration": -1, "repeat": 0, "params": params}
	return s.CreateFriendBoard(ctx, map[string]any{"conversationId": peer, "version": version, "topic": topic})
}

// UnpinDirectMessageTopic changes only the selected topic, preserving other pins.
func (s *BoardService) UnpinDirectMessageTopic(ctx context.Context, peer, topicID model.ID, version int64) (json.RawMessage, error) {
	if s == nil || s.client == nil || peer.IsEmpty() || topicID.IsEmpty() || version < 0 {
		return nil, errors.New("zalo: invalid direct message topic")
	}
	return s.MultiUnpinFriendBoard(ctx, map[string]any{"conversationId": peer, "version": version, "topics": []map[string]any{{"topicId": topicID, "topicType": 2}}})
}

// PinMessage pins a group message of any supported MsgType (text, photo, video,
// file, link, contact, sticker, gif, voice, location, poll) onto the group board.
func (s *BoardService) PinMessage(ctx context.Context, groupID model.ID, m model.Message) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	if err := requireGroupID(groupID); err != nil {
		return nil, err
	}
	params, topicType, err := s.buildPinnedMessageParams(m)
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	return s.CreateTopicV2(ctx, map[string]any{
		"grid":      groupID.StripGroupPrefix(),
		"type":      topicType,
		"color":     -16777216,
		"emoji":     "",
		"startTime": -1,
		"duration":  -1,
		"params":    string(encoded),
		"pinAct":    1,
		"repeat":    0,
		"src":       0,
		"imei":      identityIMEI(s.client),
	})
}

// PinDirectMessage pins a one-on-one message of any supported MsgType onto the
// versioned friend board.
func (s *BoardService) PinDirectMessage(ctx context.Context, peer model.ID, m model.Message, version int64) (json.RawMessage, error) {
	if s == nil || s.client == nil || peer.IsEmpty() || version < 0 {
		return nil, errors.New("zalo: invalid direct message topic")
	}
	params, topicType, err := s.buildPinnedMessageParams(m)
	if err != nil {
		return nil, err
	}
	topic := map[string]any{
		"type":      topicType,
		"color":     -16777216,
		"emoji":     "",
		"startTime": -1,
		"duration":  -1,
		"repeat":    0,
		"params":    params,
	}
	return s.CreateFriendBoard(ctx, map[string]any{
		"conversationId": peer,
		"version":        version,
		"topic":          topic,
	})
}

func (s *BoardService) buildPinnedMessageParams(m model.Message) (map[string]any, int, error) {
	if m.MsgID.IsEmpty() || m.CliMsgID == "" {
		return nil, 0, errors.New("zalo: missing message identifiers to pin")
	}
	if m.MsgType == model.MsgTypeUndo {
		return nil, 0, errors.New("zalo: recalled message cannot be pinned")
	}
	msgType := m.MsgType
	if msgType == "" {
		msgType = model.MsgTypeText
	}
	if msgType == model.MsgTypeText && m.Content == "" {
		return nil, 0, errors.New("zalo: missing original text message")
	}
	sender := m.UIDFrom
	if sender == "0" || sender.IsEmpty() {
		sender = s.client.SelfID()
	}
	if sender.IsEmpty() || sender == "0" {
		return nil, 0, errors.New("zalo: original sender is unknown")
	}
	title := m.Content
	if title == "" && m.Attachment != nil {
		if m.Attachment.Title != "" {
			title = m.Attachment.Title
		} else if m.Attachment.Description != "" {
			title = m.Attachment.Description
		}
	}
	if title == "" && m.Link != nil {
		if m.Link.Title != "" {
			title = m.Link.Title
		} else if m.Link.URL != "" {
			title = m.Link.URL
		}
	}
	params := map[string]any{
		"global_msg_id": m.MsgID,
		"client_msg_id": m.CliMsgID,
		"senderUid":     sender,
		"senderName":    m.SenderName,
		"title":         title,
	}
	topicType := 2 // MSG_TOPIC
	if msgType == model.MsgType("chat.poll") || msgType == model.MsgType("group.poll") {
		topicType = 3 // POLL_TOPIC
		if len(m.RawContent) > 0 {
			var pollData struct {
				PollID   int64  `json:"poll_id"`
				Question string `json:"question"`
			}
			if json.Unmarshal(m.RawContent, &pollData) == nil {
				if pollData.PollID != 0 {
					params["pollId"] = pollData.PollID
				}
				if pollData.Question != "" && params["title"] == "" {
					params["title"] = pollData.Question
				}
			}
		}
		return params, topicType, nil
	}
	params["msg_type"] = msgType.PCCliMsgType()
	var thumb, href string
	if m.Attachment != nil {
		thumb = m.Attachment.Thumb
		href = m.Attachment.Href
	}
	if m.Link != nil {
		if thumb == "" {
			thumb = m.Link.ThumbURL
		}
		if href == "" {
			href = m.Link.URL
		}
	}
	switch msgType {
	case model.MsgTypePhoto, model.MsgTypeVideo, model.MsgTypeGIF:
		if thumb == "" {
			thumb = href
		}
		if thumb != "" {
			params["thumb"] = thumb
		}
	case model.MsgTypeLink:
		if href != "" {
			params["href"] = href
		}
		if thumb != "" {
			params["thumb"] = thumb
		}
	case model.MsgTypeFile:
		if m.Attachment != nil && m.Attachment.Params != "" {
			params["extra"] = m.Attachment.Params
		}
	case model.MsgTypeContact:
		if href != "" {
			params["href"] = href
		}
		if thumb != "" {
			params["thumb"] = thumb
		}
		if title != "" {
			params["linkCaption"] = title
		}
		if m.Attachment != nil && m.Attachment.Action != "" {
			extra := map[string]any{"action": m.Attachment.Action}
			if m.Attachment.Action == "recommened.user" && title != "" {
				extra["dpn"] = title
			}
			if m.Attachment.Action == "recommened.link" && m.Attachment.Params != "" {
				extra["params"] = m.Attachment.Params
			}
			params["extra"] = extra
		}
	case model.MsgTypeSticker:
		if len(m.RawContent) > 0 {
			var extra map[string]any
			if json.Unmarshal(m.RawContent, &extra) == nil && len(extra) > 0 {
				params["extra"] = extra
			}
		}
	}
	return params, topicType, nil
}
