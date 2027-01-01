package client

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/model"
)

type LabelService struct {
	client *Client
}

type AliasService struct {
	client *Client
}

type QuickMsgService struct {
	client *Client
}

type AutoReplyService struct {
	client *Client
}

type QuickMsgReq struct {
	ItemID  int
	Keyword string
	Title   string
	Media   any
	Type    int
}

// The desktop editor keeps the text and its parameters together, including
// an empty title for a photo-only shortcut. Media is null when removed.
func (req QuickMsgReq) payload() map[string]any {
	return map[string]any{
		"keyword": req.Keyword,
		"message": map[string]string{"title": strings.TrimSpace(req.Title), "params": ""},
		"media":   req.Media,
		"type":    req.Type,
	}
}

type AutoReplyReq struct {
	ID         int
	Content    string
	Enable     bool
	StartTime  int64
	EndTime    int64
	Scope      int
	UIDs       []model.ID
	Recurrence []string
}

func (s *LabelService) Get(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: label service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainLabel, "/api/convlabel/get", 12161, map[string]any{"imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12161); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *LabelService) Update(ctx context.Context, labels []model.Label, version int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: label service is unavailable")
	}
	encoded, err := json.Marshal(labels)
	if err != nil {
		return nil, err
	}
	payload := map[string]any{
		"labelData": string(encoded),
		"version":   version,
		"imei":      identityIMEI(s.client),
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainLabel, "/api/convlabel/update", 12160, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12160); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *LabelService) manage(ctx context.Context, path string, cmd int, params map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: label service is unavailable")
	}
	for _, name := range []string{"labelInfo", "lsLabelInfo"} {
		if info, ok := params[name]; ok {
			data, err := json.Marshal(info)
			if err != nil {
				return nil, err
			}
			params[name] = string(data)
		}
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainLabel, "/api/convlabel/manage/"+path, cmd, params, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, cmd); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *LabelService) Create(ctx context.Context, label model.Label) (json.RawMessage, error) {
	if label.Text == "" {
		return nil, errors.New("zalo: label text required")
	}
	info := map[string]any{"text": label.Text, "color": label.Color}
	if label.Emoji != "" {
		info["emoji"] = label.Emoji
	}
	return s.manage(ctx, "add", 12163, map[string]any{"labelInfo": info, "add": append([]string{}, label.Conversations...)})
}

// Assign applies membership changes to an existing label, preserving its text, color and position.
func (s *LabelService) Assign(ctx context.Context, label model.Label, add, remove []string) (json.RawMessage, error) {
	if label.ID <= 0 || label.Text == "" {
		return nil, errors.New("zalo: existing label ID and text required")
	}
	info := map[string]any{"id": label.ID, "text": label.Text, "color": label.Color, "offset": label.Offset}
	return s.manage(ctx, "update", 12164, map[string]any{"labelInfo": info, "add": append([]string{}, add...), "remove": append([]string{}, remove...)})
}

func (s *LabelService) Delete(ctx context.Context, ids []int) (json.RawMessage, error) {
	if len(ids) == 0 {
		return nil, errors.New("zalo: label IDs required")
	}
	for _, id := range ids {
		if id <= 0 {
			return nil, errors.New("zalo: invalid label ID")
		}
	}
	return s.manage(ctx, "delete", 12165, map[string]any{"labelIds": ids})
}

// Reorder sends each label's explicit Offset.
func (s *LabelService) Reorder(ctx context.Context, labels []model.Label) (json.RawMessage, error) {
	if len(labels) == 0 {
		return nil, errors.New("zalo: labels required")
	}
	items := make([]map[string]int, len(labels))
	for i, label := range labels {
		if label.ID <= 0 {
			return nil, errors.New("zalo: invalid label ID")
		}
		items[i] = map[string]int{"id": label.ID, "offset": label.Offset}
	}
	return s.manage(ctx, "reorder", 12166, map[string]any{"lsLabelInfo": items})
}

func (s *AliasService) List(ctx context.Context, page int, count int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: alias service is unavailable")
	}
	if page <= 0 {
		page = 1
	}
	if count <= 0 {
		count = 100
	}
	payload := map[string]any{"page": page, "count": count, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainAlias, "/api/alias/list", 12200, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12200); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *AliasService) ListV2(ctx context.Context) (json.RawMessage, error) {
	return s.ListV2Page(ctx, 1, 100)
}

// ListV2Page fetches a specific page of aliases from /api/alias/list/v2 (cmd 12205).
func (s *AliasService) ListV2Page(ctx context.Context, page int, count int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: alias service is unavailable")
	}
	if page <= 0 {
		page = 1
	}
	if count <= 0 {
		count = 100
	}
	payload := map[string]any{"page": page, "count": count, "src": -1, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainAlias, "/api/alias/list/v2", 12205, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12205); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *AliasService) Update(ctx context.Context, uid model.ID, alias string) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: alias service is unavailable")
	}
	payload := map[string]any{"friendId": uid, "userid": uid, "alias": alias, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainAlias, "/api/alias/update", 12201, payload, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 12201)
}

func (s *AliasService) Remove(ctx context.Context, uid model.ID) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: alias service is unavailable")
	}
	payload := map[string]any{"friendId": uid, "userid": uid, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainAlias, "/api/alias/remove", 12202, payload, nil)
	if err != nil {
		return err
	}
	return checkEnvelope(env, 12202)
}

func (s *QuickMsgService) List(ctx context.Context, version int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: quick message service is unavailable")
	}
	imei, _, language, _ := s.client.http.Identity()
	if language == "" {
		language = "vi"
	}
	payload := map[string]any{"version": version, "lang": language, "imei": imei}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainQuickMessage, "/api/quickmessage/list", 12025, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12025); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *QuickMsgService) Create(ctx context.Context, req QuickMsgReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: quick message service is unavailable")
	}
	payload := req.payload()
	payload["imei"] = identityIMEI(s.client)
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainQuickMessage, "/api/quickmessage/create", 12029, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12029); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *QuickMsgService) Update(ctx context.Context, req QuickMsgReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: quick message service is unavailable")
	}
	payload := req.payload()
	payload["itemId"] = req.ItemID
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainQuickMessage, "/api/quickmessage/update", 12026, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12026); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *QuickMsgService) Delete(ctx context.Context, itemIDs []int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: quick message service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainQuickMessage, "/api/quickmessage/delete", 12032, map[string]any{"itemIds": itemIDs}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12032); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *AutoReplyService) List(ctx context.Context, version int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: auto reply service is unavailable")
	}
	_, _, language, _ := s.client.http.Identity()
	if language == "" {
		language = "vi"
	}
	payload := map[string]any{"version": version, "cliLang": language}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainAutoReply, "/api/autoreply/list", 12048, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12048); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *AutoReplyService) Create(ctx context.Context, req AutoReplyReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: auto reply service is unavailable")
	}
	_, _, language, _ := s.client.http.Identity()
	if language == "" {
		language = "vi"
	}
	recurrence := req.Recurrence
	if len(recurrence) == 0 {
		recurrence = []string{"RRULE:FREQ=DAILY;"}
	}
	payload := map[string]any{
		"cliLang":    language,
		"enable":     req.Enable,
		"content":    req.Content,
		"startTime":  req.StartTime,
		"endTime":    req.EndTime,
		"recurrence": recurrence,
		"scope":      req.Scope,
		"uids":       model.StringsFromIDs(req.UIDs),
	}
	env, err := s.client.http.SessionPostQueryEncrypted(ctx, endpoints.DomainAutoReply, "/api/autoreply/create", payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12049); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *AutoReplyService) Update(ctx context.Context, req AutoReplyReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: auto reply service is unavailable")
	}
	_, _, language, _ := s.client.http.Identity()
	if language == "" {
		language = "vi"
	}
	recurrence := req.Recurrence
	if len(recurrence) == 0 {
		recurrence = []string{"RRULE:FREQ=DAILY;"}
	}
	payload := map[string]any{
		"id":         req.ID,
		"cliLang":    language,
		"enable":     req.Enable,
		"content":    req.Content,
		"startTime":  req.StartTime,
		"endTime":    req.EndTime,
		"recurrence": recurrence,
		"scope":      req.Scope,
		"uids":       model.StringsFromIDs(req.UIDs),
	}
	env, err := s.client.http.SessionPostQueryEncrypted(ctx, endpoints.DomainAutoReply, "/api/autoreply/update", payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12050); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *AutoReplyService) Delete(ctx context.Context, id int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: auto reply service is unavailable")
	}
	_, _, language, _ := s.client.http.Identity()
	if language == "" {
		language = "vi"
	}
	env, err := s.client.http.SessionPostQueryEncrypted(ctx, endpoints.DomainAutoReply, "/api/autoreply/delete", map[string]any{"id": id, "cliLang": language}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12051); err != nil {
		return nil, err
	}
	return env.Data, nil
}
