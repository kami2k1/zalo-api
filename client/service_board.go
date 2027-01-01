package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/model"
)

type BoardService struct {
	client *Client
}

type PollService struct {
	client *Client
}

type CreatePollReq struct {
	GroupID           model.ID
	Question          string
	Options           []string
	ExpiredTime       int64
	AllowMultiChoices bool
	AllowAddNewOption bool
	HideVotePreview   bool
	PinAct            bool // Pin the newly created poll when group permissions allow it.
	IsAnonymous       bool
	PollType          int
	Src               int
}

func (s *BoardService) List(ctx context.Context, groupID model.ID, boardType int, page int, count int, lastID string) (json.RawMessage, error) {
	return s.ListPage(ctx, groupID, boardType, page, count, lastID, 0)
}

// ListPage carries both parts of the PC board cursor across pages.
func (s *BoardService) ListPage(ctx context.Context, groupID model.ID, boardType, page, count int, lastID string, lastType int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	if page <= 0 {
		page = 1
	}
	if count <= 0 {
		count = 20
	}
	payload := map[string]any{
		"group_id":   groupID.StripGroupPrefix(),
		"board_type": boardType,
		"page":       page,
		"count":      count,
		"last_id":    lastID,
		"last_type":  lastType,
		"imei":       identityIMEI(s.client),
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupBoard, "/api/board/list", 12140, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12140); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) ListPins(ctx context.Context, groupID model.ID, version int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	payload := map[string]any{
		"groupId":      groupID.StripGroupPrefix(),
		"boardVersion": version,
		"imei":         identityIMEI(s.client),
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupBoard, "/api/board/pin/list", 12001, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12001); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) UpdatePinOrder(ctx context.Context, groupID model.ID, topics any, version int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	payload := map[string]any{
		"groupId":      groupID.StripGroupPrefix(),
		"topics":       topics,
		"boardVersion": version,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroupBoard, "/api/board/pin/update", 12002, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12002); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) Pin(ctx context.Context, groupID model.ID, topicID string, boardType int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	payload := map[string]any{
		"grid":    groupID.StripGroupPrefix(),
		"topicId": topicID,
		"type":    boardType,
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupBoard, "/api/board/pin", 12144, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12144); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) PinV2(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupBoard, "/api/board/pinv2", 12004, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12004); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) Unpin(ctx context.Context, groupID model.ID, topicID string, boardType int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	payload := map[string]any{
		"grid": groupID.StripGroupPrefix(),
		"imei": identityIMEI(s.client),
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupBoard, "/api/board/unpin", 12145, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12145); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) UnpinV2(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupBoard, "/api/board/unpinv2", 12005, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12005); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) MultiUnpin(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupBoard, "/api/board/multi_unpin", 12010, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12010); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) CreateTopic(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroupBoard, "/api/board/topic/create", 12141, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12141); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) CreateTopicV2(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroupBoard, "/api/board/topic/createv2", 12007, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12007); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) UpdateTopic(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroupBoard, "/api/board/topic/update", 12142, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12142); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) UpdateTopicV2(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroupBoard, "/api/board/topic/updatev2", 12008, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12008); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) RemoveTopic(ctx context.Context, groupID model.ID, topicID string, boardType int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	payload := map[string]any{
		"grid":    groupID.StripGroupPrefix(),
		"topicId": topicID,
		"imei":    identityIMEI(s.client),
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroupBoard, "/api/board/topic/remove", 12143, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12143); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) CreateOneOne(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroupBoard, "/api/board/oneone/create", 12429, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12429); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) UpdateOneOne(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroupBoard, "/api/board/oneone/update", 12430, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12430); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) RemoveOneOne(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroupBoard, "/api/board/oneone/remove", 12431, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12431); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) ListOneOne(ctx context.Context, toUID model.ID, page int, count int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	if page <= 0 {
		page = 1
	}
	if count <= 0 {
		count = 20
	}
	objectData, err := jsonString(map[string]any{
		"uid":        toUID,
		"board_type": 0,
		"page":       page,
		"count":      count,
		"last_id":    0,
		"last_type":  0,
	})
	if err != nil {
		return nil, err
	}
	payload := map[string]any{
		"objectData": objectData,
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupBoard, "/api/board/oneone/list", 12432, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12432); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) ListReminders(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupBoard, "/api/board/listReminder", 12425, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12425); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) GetReminder(ctx context.Context, groupID model.ID, topicID string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	payload := map[string]any{
		"eventId": topicID,
		"imei":    identityIMEI(s.client),
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupBoard, "/api/board/topic/getReminder", 12088, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12088); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) UpdateEventResponse(ctx context.Context, groupID model.ID, topicID string, status int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	payload := map[string]any{
		"grid":    groupID.StripGroupPrefix(),
		"type":    status,
		"eventId": topicID,
		"imei":    identityIMEI(s.client),
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroupBoard, "/api/board/topic/updateEventResponse", 12087, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12087); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) ListEventResponses(ctx context.Context, groupID model.ID, topicID string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	payload := map[string]any{
		"eventId": topicID,
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupBoard, "/api/board/topic/listResponseEvent", 12086, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12086); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) CreateTodo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainBoard, "/api/board/personal/todo/create", 12413, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12413); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) UpdateTodo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainBoard, "/api/board/personal/todo/update", 12414, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12414); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) DeleteTodo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainBoard, "/api/board/personal/delete", 12415, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12415); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) ListTodos(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainBoard, "/api/board/personal/list", 12416, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12416); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) GetTodo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainBoard, "/api/board/personal/get", 12417, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12417); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) UpdateTodoStatus(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainBoard, "/api/board/personal/todo/status", 12418, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12418); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) DingTodo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainBoard, "/api/board/personal/todo/ding", 12426, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12426); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) AckDingTodo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainBoard, "/api/board/personal/todo/dingack", 12427, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12427); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) VerifyTodo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainBoard, "/api/board/personal/todo/verify", 12603, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12603); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// friendBoardParams follows getEncodedParams in the PC client. Prepare a
// copy because topic.params and its extra field are nested JSON strings.
func (s *BoardService) friendBoardParams(payload map[string]any) (map[string]any, error) {
	imei, _, lang, _ := s.client.http.Identity()
	if lang == "" {
		lang = "vi"
	}
	req := map[string]any{"version": 0, "lang": lang, "imei": imei}
	maps.Copy(req, payload)
	if topic, ok := req["topic"].(map[string]any); ok && topic != nil {
		topic = maps.Clone(topic)
		if topic["src"] == nil {
			topic["src"] = -1
		}
		if topic["pinAct"] == nil {
			topic["pinAct"] = 1
		}
		if params, ok := topic["params"].(map[string]any); ok && params != nil {
			params = maps.Clone(params)
			if extra, ok := params["extra"].(map[string]any); ok && extra != nil {
				raw, err := json.Marshal(extra)
				if err != nil {
					return nil, err
				}
				params["extra"] = string(raw)
			}
			raw, err := json.Marshal(params)
			if err != nil {
				return nil, err
			}
			topic["params"] = string(raw)
		}
		req["topic"] = topic
	}
	return req, nil
}

func (s *BoardService) CreateFriendBoard(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	req, err := s.friendBoardParams(payload)
	if err != nil {
		return nil, err
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFriendBoard, "/api/friendboard/create", 12067, req, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12067); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) ListFriendBoard(ctx context.Context, conversationID model.ID, version int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	payload := map[string]any{
		"conversationId": conversationID,
		"version":        version,
		"imei":           identityIMEI(s.client),
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFriendBoard, "/api/friendboard/list", 12065, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12065); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) ReorderFriendBoard(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	req, err := s.friendBoardParams(payload)
	if err != nil {
		return nil, err
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFriendBoard, "/api/friendboard/reorder", 12068, req, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12068); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *BoardService) MultiUnpinFriendBoard(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: board service is unavailable")
	}
	req, err := s.friendBoardParams(payload)
	if err != nil {
		return nil, err
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFriendBoard, "/api/friendboard/multi_unpin", 12069, req, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12069); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *PollService) Create(ctx context.Context, req CreatePollReq) (*model.Poll, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: poll service is unavailable")
	}
	if err := requireGroupID(req.GroupID); err != nil {
		return nil, err
	}
	src := req.Src
	if src == 0 {
		src = 1
	}
	payload := map[string]any{
		"group_id":             req.GroupID.StripGroupPrefix(),
		"question":             req.Question,
		"options":              req.Options,
		"expired_time":         req.ExpiredTime,
		"pinAct":               req.PinAct,
		"allow_multi_choices":  req.AllowMultiChoices,
		"allow_add_new_option": req.AllowAddNewOption && !req.HideVotePreview,
		"is_hide_vote_preview": req.HideVotePreview,
		"is_anonymous":         req.IsAnonymous,
		"poll_type":            req.PollType,
		"src":                  src,
		"imei":                 identityIMEI(s.client),
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroupPoll, "/api/poll/create", 12080, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12080); err != nil {
		return nil, err
	}
	return decodePoll(env.Data)
}

func (s *PollService) GetDetail(ctx context.Context, pollID int64) (*model.Poll, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: poll service is unavailable")
	}
	payload := map[string]any{"poll_id": pollID, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupPoll, "/api/poll/detail", 12081, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12081); err != nil {
		return nil, err
	}
	return decodePoll(env.Data)
}

// PollNewOption matches the Zalo PC new_options entry for /api/poll/option/add.
type PollNewOption struct {
	Content string `json:"content"`
	Voted   bool   `json:"voted"`
}

func (s *PollService) AddOption(ctx context.Context, pollID int64, optionText string) (*model.Poll, error) {
	return s.AddOptions(ctx, pollID, []PollNewOption{{Content: optionText, Voted: true}}, nil)
}

// AddOptions adds one or more new poll options while preserving existing votes,
// matching Zalo PC addNewOptionPoll (cmd 12083).
func (s *PollService) AddOptions(ctx context.Context, pollID int64, options []PollNewOption, votedOptionIDs []int64) (*model.Poll, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: poll service is unavailable")
	}
	if options == nil {
		options = []PollNewOption{}
	}
	if votedOptionIDs == nil {
		votedOptionIDs = []int64{}
	}
	encodedOptions, err := json.Marshal(options)
	if err != nil {
		return nil, err
	}
	payload := map[string]any{
		"poll_id":          pollID,
		"new_options":      string(encodedOptions),
		"voted_option_ids": votedOptionIDs,
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupPoll, "/api/poll/option/add", 12083, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12083); err != nil {
		return nil, err
	}
	return decodePoll(env.Data)
}

func (s *PollService) Vote(ctx context.Context, pollID int64, optionIDs []int64) (*model.Poll, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: poll service is unavailable")
	}
	if optionIDs == nil {
		optionIDs = []int64{}
	}
	payload := map[string]any{"poll_id": pollID, "option_ids": optionIDs, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupPoll, "/api/poll/vote", 12084, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12084); err != nil {
		return nil, err
	}
	return decodePoll(env.Data)
}

func (s *PollService) Share(ctx context.Context, pollID int64) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: poll service is unavailable")
	}
	payload := map[string]any{"poll_id": pollID, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroupPoll, "/api/poll/share", 12085, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12085); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *PollService) End(ctx context.Context, pollID int64) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: poll service is unavailable")
	}
	payload := map[string]any{"poll_id": pollID, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroupPoll, "/api/poll/end", 12089, payload, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 12089)
}

func decodePoll(raw json.RawMessage) (*model.Poll, error) {
	data, err := responseData(raw)
	if err != nil {
		return nil, err
	}
	var poll model.Poll
	if err := json.Unmarshal(data, &poll); err != nil {
		return nil, fmt.Errorf("zalo: decode poll: %w", err)
	}
	poll.Raw = append(json.RawMessage(nil), data...)
	return &poll, nil
}
