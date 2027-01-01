package client

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/internal/ws"
	"github.com/kami2k1/zalo-api/model"
)

type ConvService struct {
	client *Client
}

type UnreadMarkTarget struct {
	TargetID model.ID
	IsGroup  bool
}

type AutoDeleteReq struct {
	ThreadID model.ID
	IsGroup  bool
	TTL      int64
}

func (s *ConvService) GetLastMsgs(ctx context.Context, threadIDLastMsgID any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: conv service is unavailable")
	}
	encoded, err := jsonString(threadIDLastMsgID)
	if err != nil {
		return nil, err
	}
	payload := map[string]any{
		"threadIdLocalMsgId": encoded,
		"imei":               identityIMEI(s.client),
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainConversation, "/api/preloadconvers/get-last-msgs", 10053, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 10053); err != nil {
		return nil, err
	}
	return preloadResponse(env.Data, 10053)
}

func (s *ConvService) GetLastSeen(ctx context.Context, threadIDs any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: conv service is unavailable")
	}
	encoded, err := jsonString(threadIDs)
	if err != nil {
		return nil, err
	}
	// Zalo PC uses GET_LAST_DELIVER_SEEN (577/0) while the socket is
	// connected. HTTP is also needed before AUTHEN and during reconnects.
	var ids struct {
		Group  []string `json:"group"`
		OneOne []string `json:"oneone"`
	}
	if json.Unmarshal([]byte(encoded), &ids) == nil && ids.Group != nil && ids.OneOne != nil {
		raw, err := s.client.requestSocket(ctx, ws.CmdGetLastDeliverSeen, map[string]any{
			"group": ids.Group, "oneone": ids.OneOne,
		}, 3*time.Second)
		if err == nil {
			return preloadResponse(raw, int(ws.CmdGetLastDeliverSeen))
		}
		if ctx.Err() != nil || (!errors.Is(err, ErrSocketClosed) && !errors.Is(err, context.DeadlineExceeded)) {
			return nil, err
		}
	}
	payload := map[string]any{
		"param": encoded,
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainChat, "/api/preloadconvers/get-last-seen", 12009, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12009); err != nil {
		return nil, err
	}
	return preloadResponse(env.Data, 12009)
}

// The HTTP result can contain a second, stringified response. Check its
// status before exposing previews or read watermarks. An inner failure is
// not an empty, successful inbox.
func preloadResponse(raw json.RawMessage, cmd int) (json.RawMessage, error) {
	for range 4 {
		data := replyObject(raw)
		var result socketReply
		if len(data) == 0 || json.Unmarshal(data, &result) != nil {
			return nil, errors.New("zalo: invalid preload response")
		}
		if code := result.code(); code != 0 {
			return nil, &APIError{ServiceCode: cmd, ErrorCode: code, Message: result.ErrorMessage, Data: result.Data}
		}
		if len(result.Data) == 0 {
			return data, nil
		}
		raw = result.Data
	}
	return nil, errors.New("zalo: too many nested preload responses")
}

func (s *ConvService) GetUnreadMarks(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: conv service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainConversation, "/api/conv/getUnreadMark", 12011, map[string]any{}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12011); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ConvService) AddUnreadMark(ctx context.Context, targets []UnreadMarkTarget) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: conv service is unavailable")
	}
	paramJSON, err := buildUnreadMarkParam(targets, identityIMEI(s.client), false)
	if err != nil {
		return nil, err
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainConversation, "/api/conv/addUnreadMark", 12013, map[string]any{"param": paramJSON}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12013); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ConvService) RemoveUnreadMark(ctx context.Context, targets []UnreadMarkTarget) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: conv service is unavailable")
	}
	paramJSON, err := buildUnreadMarkParam(targets, "", true)
	if err != nil {
		return nil, err
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainConversation, "/api/conv/removeUnreadMark", 12014, map[string]any{"param": paramJSON}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12014); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ConvService) ListPinned(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: conv service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainConversation, "/api/pinconvers/list", 12120, map[string]any{"imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12120); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ConvService) UpdatePinned(ctx context.Context, version int, conversations []string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: conv service is unavailable")
	}
	if conversations == nil {
		conversations = []string{}
	}
	payload := map[string]any{
		"version":       version,
		"conversations": conversations,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainConversation, "/api/pinconvers/update", 12121, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12121); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ConvService) UpdatePinnedV2(ctx context.Context, conversations []string, actionType int64) (json.RawMessage, error) {
	return s.UpdatePinnedInTab(ctx, conversations, actionType, 0)
}

// UpdatePinnedInTab updates pinned conversations in the specified inbox tab
// (tab 0 = Priority / Ưu tiên, tab 1 = Other / Khác; actionType 1 = pin, 2 = unpin).
func (s *ConvService) UpdatePinnedInTab(ctx context.Context, conversations []string, actionType int64, tab int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: conv service is unavailable")
	}
	if conversations == nil {
		conversations = []string{}
	}
	payload := map[string]any{
		"actionType":    actionType,
		"conversations": conversations,
		"tab":           tab,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainConversation, "/api/pinconvers/updatev2", 12122, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12122); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ConvService) ListSuggested(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: conv service is unavailable")
	}
	_, _, language, _ := s.client.http.Identity()
	if language == "" {
		language = "vi"
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainConversation, "/api/suggestconvers/list", 11233, map[string]any{"language": language}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11233); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ConvService) ListHidden(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: conv service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainConversation, "/api/hiddenconvers/get-all", 10048, map[string]any{"imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 10048); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ConvService) AddRemoveHidden(ctx context.Context, addThreads []model.HiddenConv, delThreads []model.HiddenConv) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: conv service is unavailable")
	}
	if addThreads == nil {
		addThreads = []model.HiddenConv{}
	}
	if delThreads == nil {
		delThreads = []model.HiddenConv{}
	}
	addJSON, err := json.Marshal(addThreads)
	if err != nil {
		return nil, err
	}
	delJSON, err := json.Marshal(delThreads)
	if err != nil {
		return nil, err
	}
	payload := map[string]any{
		"add_threads": string(addJSON),
		"del_threads": string(delJSON),
		"imei":        identityIMEI(s.client),
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainConversation, "/api/hiddenconvers/add-remove", 10049, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 10049); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ConvService) UpdateHiddenPIN(ctx context.Context, rawOrHashedPIN string) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: conv service is unavailable")
	}
	pin := rawOrHashedPIN
	if len(pin) != 32 {
		sum := md5.Sum([]byte(pin))
		pin = hex.EncodeToString(sum[:])
	}
	payload := map[string]any{
		"new_pin": pin,
		"imei":    identityIMEI(s.client),
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainConversation, "/api/hiddenconvers/update-pin", 10050, payload, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 10050)
}

func (s *ConvService) ResetHidden(ctx context.Context) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: conv service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainConversation, "/api/hiddenconvers/reset", 10051, map[string]any{"imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 10051)
}

func (s *ConvService) GetAutoDelete(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: conv service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainConversation, "/api/conv/autodelete/getConvers", 12022, map[string]any{}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12022); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ConvService) UpdateAutoDelete(ctx context.Context, req AutoDeleteReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: conv service is unavailable")
	}
	isGroup := 0
	threadID := req.ThreadID.String()
	if req.IsGroup {
		isGroup = 1
		threadID = req.ThreadID.StripGroupPrefix()
	}
	_, _, language, _ := s.client.http.Identity()
	if language == "" {
		language = "vi"
	}
	payload := map[string]any{
		"threadId":   threadID,
		"isGroup":    isGroup,
		"ttl":        req.TTL,
		"clientLang": language,
	}
	env, err := s.client.http.SessionPostQueryEncrypted(ctx, endpoints.DomainConversation, "/api/conv/autodelete/updateConvers", payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12023); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ConvService) ListArchived(ctx context.Context, version int64) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: conv service is unavailable")
	}
	payload := map[string]any{"version": version, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainLabel, "/api/archivedchat/list", 12076, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12076); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ConvService) UpdateArchived(ctx context.Context, actionType int, conversations any, version int64) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: conv service is unavailable")
	}
	payload := map[string]any{
		"actionType": actionType,
		"ids":        conversations,
		"version":    version,
		"imei":       identityIMEI(s.client),
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainLabel, "/api/archivedchat/update", 12077, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12077); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ConvService) GetGroupOfflineCM(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: conv service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainConversation, "/api/conv/cm/grOfl", 12300, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12300); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// The PC client uses separate wire formats for adding and removing marks.
// A conversation-only mark uses the PC sentinel for an unspecified message.
func buildUnreadMarkParam(targets []UnreadMarkTarget, imei string, remove bool) (string, error) {
	now := time.Now().UnixMilli()
	groups, users := []any{}, []any{}
	groupData, userData := []any{}, []any{}
	seen := make(map[UnreadMarkTarget]bool, len(targets))
	for _, t := range targets {
		if t.IsGroup {
			t.TargetID = model.ID(t.TargetID.StripGroupPrefix())
		}
		if t.TargetID.IsEmpty() || t.TargetID == "0" {
			return "", errors.New("zalo: invalid unread mark target")
		}
		if seen[t] {
			continue
		}
		seen[t] = true
		row := map[string]any{"id": t.TargetID, "ts": now}
		var entry any = row
		if remove {
			entry = t.TargetID
			if t.IsGroup {
				groupData = append(groupData, row)
			} else {
				userData = append(userData, row)
			}
		} else {
			row["cliMsgId"] = "-1"
			row["fromUid"] = "-1"
		}
		if t.IsGroup {
			groups = append(groups, entry)
		} else {
			users = append(users, entry)
		}
	}
	if len(seen) == 0 {
		return "", errors.New("zalo: missing unread mark targets")
	}
	param := map[string]any{"convsGroup": groups, "convsUser": users}
	if remove {
		param["convsGroupData"], param["convsUserData"] = groupData, userData
	} else {
		param["imei"] = imei
	}
	encoded, err := json.Marshal(param)
	return string(encoded), err
}

func jsonString(v any) (string, error) {
	if s, ok := v.(string); ok {
		return s, nil
	}
	encoded, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

type BlockSharingReq struct {
	ThreadID model.ID
	IsGroup  bool
	Enabled  bool
}

func (s *ConvService) GetBlockSharing(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: conv service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainConversation, "/api/conv/blocksharing/getConvers", 12178, map[string]any{}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12178); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *ConvService) UpdateBlockSharing(ctx context.Context, req BlockSharingReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: conv service is unavailable")
	}
	id := req.ThreadID.String()
	group, enabled := 0, 0
	if req.IsGroup {
		group = 1
		id = req.ThreadID.StripGroupPrefix()
	}
	if req.Enabled {
		enabled = 1
	}
	if id == "" {
		return nil, errors.New("zalo: thread ID required")
	}
	_, _, lang, _ := s.client.http.Identity()
	params := map[string]any{"threadId": id, "isGroup": group, "isEnabled": enabled, "clientLang": lang}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainConversation, "/api/conv/blocksharing/updateConvers", 12179, params, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12179); err != nil {
		return nil, err
	}
	return env.Data, nil
}
