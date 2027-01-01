package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strconv"
	"strings"
	"time"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/internal/httpclient"
	"github.com/kami2k1/zalo-api/internal/ws"
	"github.com/kami2k1/zalo-api/model"
)

// MaxCloudMsgID is Zalo PC's sentinel upper bound (2^63, MSG_ID_CONST.MAX_MSG_ID)
// used when fetching the newest cloud message page via /api/cm/getrecentv2.
const MaxCloudMsgID = "9223372036854775808"

// CloudHistoryReq configures a structured /api/cm/getrecentv2, /api/cm/getoldv2,
// or /api/cm/rgetv2 request.
type CloudHistoryReq struct {
	GroupID     model.ID
	GlobalMsgID model.ID
	Count       int
	LocalMsgIDs []string
	Src         int
	IsOA        bool
	MsgJump     bool
	NRetry      int
}

// CloudHistoryPage holds the decoded structured response from /api/cm/getrecentv2,
// /api/cm/getoldv2, and /api/cm/rgetv2 without dropping message metadata.
type CloudHistoryPage struct {
	GroupID    model.ID        `json:"groupId,omitempty"`
	Messages   []model.Message `json:"messages"`
	LastMsgID  model.ID        `json:"lastMsgId,omitempty"`
	MinMsgID   model.ID        `json:"minMsgId,omitempty"`
	MaxMsgID   model.ID        `json:"maxMsgId,omitempty"`
	Total      int             `json:"total,omitempty"`
	IsOld      bool            `json:"isOld"`
	HasMore    bool            `json:"hasMore"`
	IsLastPage bool            `json:"isLastPage"`
	Raw        json.RawMessage `json:"raw,omitempty"`
}

type CloudService struct {
	client *Client
}

type TranslateService struct {
	client *Client
}

type SettingService struct {
	client *Client
}

func stripCloudGroupID(v any) any {
	switch id := v.(type) {
	case string:
		return strings.TrimPrefix(id, "g")
	case model.ID:
		return id.StripGroupPrefix()
	default:
		return v
	}
}

func normalizeCloudMsgIDs(v any) any {
	switch ids := v.(type) {
	case nil:
		return []any{}
	case []string:
		if len(ids) == 0 {
			return []any{}
		}
		return ids
	case []model.ID:
		if len(ids) == 0 {
			return []any{}
		}
		return model.StringsFromIDs(ids)
	case []any:
		if len(ids) == 0 {
			return []any{}
		}
		return ids
	default:
		return v
	}
}

func isTruthyFlag(v any) bool {
	switch val := v.(type) {
	case bool:
		return val
	case int:
		return val != 0
	case int64:
		return val != 0
	case uint:
		return val != 0
	case uint64:
		return val != 0
	case float64:
		return val != 0
	case string:
		s := strings.TrimSpace(strings.ToLower(val))
		return s == "1" || s == "true"
	default:
		return false
	}
}

// cloudPage builds a private copy. Initial newest /api/cm/getrecentv2 &
// /api/cm/getoldv2 loads default globalMsgId to MaxCloudMsgID (2^63) matching
// Zalo PC, while jump/range lookups default to "0" and omit IMEI.
func (s *CloudService) cloudPage(payload map[string]any, jump bool) map[string]any {
	defaultGlobalID := MaxCloudMsgID
	if jump {
		defaultGlobalID = "0"
	}
	req := map[string]any{"globalMsgId": defaultGlobalID, "count": 50, "msgIds": []any{}, "src": -1}
	if jump {
		req["msgJump"] = 1
	} else {
		req["imei"] = identityIMEI(s.client)
	}
	for key, value := range payload {
		if value == nil || key == "nretry" {
			continue
		}
		if key == "globalMsgId" {
			switch gid := value.(type) {
			case string:
				if strings.TrimSpace(gid) == "" {
					continue
				}
				req[key] = gid
			case model.ID:
				if gid.IsEmpty() {
					continue
				}
				req[key] = gid.String()
			default:
				req[key] = value
			}
			continue
		}
		req[key] = value
	}
	if req["groupId"] != nil {
		req["groupId"] = stripCloudGroupID(req["groupId"])
	}
	if ids, ok := req["localMsgIds"]; ok {
		if payload == nil || payload["msgIds"] == nil {
			req["msgIds"] = ids
		}
		delete(req, "localMsgIds")
	}
	req["msgIds"] = normalizeCloudMsgIDs(req["msgIds"])
	if src := req["src"]; src == 0 || src == float64(0) || src == false || src == "" {
		req["src"] = -1
	}
	if rawOA, ok := req["isOA"]; ok {
		if isTruthyFlag(rawOA) {
			req["isOA"] = 1
		} else {
			delete(req, "isOA")
		}
	}
	if flag, ok := req["msgJump"].(bool); ok {
		if flag {
			req["msgJump"] = 1
		} else {
			req["msgJump"] = 0
		}
	}
	return req
}

func cloudRetryValue(payload map[string]any) string {
	retry := "0"
	if payload != nil {
		if v := payload["nretry"]; v != nil {
			if n, err := strconv.ParseUint(fmt.Sprint(v), 10, 32); err == nil {
				retry = strconv.FormatUint(n, 10)
			}
		}
	}
	return retry
}

func cloudRetryHeaders(payload map[string]any) map[string]string {
	return map[string]string{"nretry": cloudRetryValue(payload)}
}

func cloudRetryQuery(payload map[string]any) map[string]string {
	return map[string]string{"nretry": cloudRetryValue(payload)}
}

func (req CloudHistoryReq) toPayload(jump bool) map[string]any {
	out := map[string]any{
		"groupId": req.GroupID.StripGroupPrefix(),
	}
	if !req.GlobalMsgID.IsEmpty() {
		out["globalMsgId"] = req.GlobalMsgID.String()
	}
	if req.Count > 0 {
		out["count"] = req.Count
	}
	if len(req.LocalMsgIDs) > 0 {
		out["msgIds"] = append([]string(nil), req.LocalMsgIDs...)
	}
	if req.Src != 0 {
		out["src"] = req.Src
	}
	if req.IsOA {
		out["isOA"] = 1
	}
	if jump {
		out["msgJump"] = req.MsgJump
	}
	if req.NRetry > 0 {
		out["nretry"] = req.NRetry
	}
	return out
}

func parseFlexibleBool(raw json.RawMessage) (val bool, present bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return false, false
	}
	var b bool
	if json.Unmarshal(trimmed, &b) == nil {
		return b, true
	}
	var n int64
	if json.Unmarshal(trimmed, &n) == nil {
		return n != 0, true
	}
	var s string
	if json.Unmarshal(trimmed, &s) == nil {
		s = strings.TrimSpace(strings.ToLower(s))
		return s == "1" || s == "true", true
	}
	return false, true
}

func parseFlexibleInt(raw json.RawMessage) int {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return 0
	}
	var n int
	if json.Unmarshal(trimmed, &n) == nil {
		return n
	}
	var s string
	if json.Unmarshal(trimmed, &s) == nil {
		if parsed, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
			return parsed
		}
	}
	return 0
}

// ParseCloudHistoryPage decodes a /api/cm/getrecentv2, /api/cm/getoldv2, or
// /api/cm/rgetv2 JSON response into a structured CloudHistoryPage, handling
// both "groupMsgs" and "msgs", flexible boolean flags ("isOld", "hasMore",
// "more", "isLastPage"), and cursor range fields ("lastMsgId", "minMsgId",
// "maxMsgId").
func ParseCloudHistoryPage(raw json.RawMessage) (CloudHistoryPage, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return CloudHistoryPage{}, errors.New("zalo: empty cloud history response")
	}
	// Unwrap optional stringified JSON object and optional outer {"data": {...}}.
	for depth := 0; depth < 2; depth++ {
		if len(trimmed) > 0 && trimmed[0] == '"' {
			var encoded string
			if err := json.Unmarshal(trimmed, &encoded); err != nil {
				return CloudHistoryPage{}, err
			}
			trimmed = bytes.TrimSpace([]byte(encoded))
			continue
		}
		var outer struct {
			Data       json.RawMessage `json:"data"`
			GroupMsgs  json.RawMessage `json:"groupMsgs"`
			Msgs       json.RawMessage `json:"msgs"`
			LastMsgID  json.RawMessage `json:"lastMsgId"`
			HasMore    json.RawMessage `json:"hasMore"`
			More       json.RawMessage `json:"more"`
			IsOld      json.RawMessage `json:"isOld"`
			IsLastPage json.RawMessage `json:"isLastPage"`
		}
		if len(trimmed) > 0 && trimmed[0] == '{' && json.Unmarshal(trimmed, &outer) == nil &&
			len(outer.GroupMsgs) == 0 && len(outer.Msgs) == 0 && len(outer.LastMsgID) == 0 &&
			len(outer.HasMore) == 0 && len(outer.More) == 0 && len(outer.IsOld) == 0 && len(outer.IsLastPage) == 0 {
			inner := bytes.TrimSpace(outer.Data)
			if len(inner) > 0 && (inner[0] == '{' || inner[0] == '"') {
				trimmed = inner
				continue
			}
		}
		break
	}
	var wire struct {
		GroupID    model.ID          `json:"groupId"`
		GroupMsgs  []json.RawMessage `json:"groupMsgs"`
		Msgs       []json.RawMessage `json:"msgs"`
		LastMsgID  model.ID          `json:"lastMsgId"`
		MinMsgID   model.ID          `json:"minMsgId"`
		MaxMsgID   model.ID          `json:"maxMsgId"`
		Total      json.RawMessage   `json:"total"`
		IsOld      json.RawMessage   `json:"isOld"`
		HasMore    json.RawMessage   `json:"hasMore"`
		More       json.RawMessage   `json:"more"`
		IsLastPage json.RawMessage   `json:"isLastPage"`
	}
	if err := json.Unmarshal(trimmed, &wire); err != nil {
		return CloudHistoryPage{}, err
	}
	rawMsgs := make([]json.RawMessage, 0, len(wire.GroupMsgs)+len(wire.Msgs))
	rawMsgs = append(rawMsgs, wire.GroupMsgs...)
	rawMsgs = append(rawMsgs, wire.Msgs...)
	msgs := make([]model.Message, 0, len(rawMsgs))
	for _, item := range rawMsgs {
		var m model.Message
		if err := json.Unmarshal(item, &m); err != nil {
			return CloudHistoryPage{}, err
		}
		msgs = append(msgs, m)
	}
	isOld, _ := parseFlexibleBool(wire.IsOld)
	hasMore, hasMoreSet := parseFlexibleBool(wire.HasMore)
	more, moreSet := parseFlexibleBool(wire.More)
	isLastPage, isLastPageSet := parseFlexibleBool(wire.IsLastPage)
	effectiveHasMore := false
	switch {
	case hasMoreSet:
		effectiveHasMore = hasMore
	case moreSet:
		effectiveHasMore = more
	case isLastPageSet:
		effectiveHasMore = !isLastPage
	}
	if !isLastPageSet && (hasMoreSet || moreSet) {
		isLastPage = !effectiveHasMore
	}
	return CloudHistoryPage{
		GroupID:    wire.GroupID,
		Messages:   msgs,
		LastMsgID:  wire.LastMsgID,
		MinMsgID:   wire.MinMsgID,
		MaxMsgID:   wire.MaxMsgID,
		Total:      parseFlexibleInt(wire.Total),
		IsOld:      isOld,
		HasMore:    effectiveHasMore,
		IsLastPage: isLastPage,
		Raw:        append(json.RawMessage(nil), trimmed...),
	}, nil
}

func (s *CloudService) GetRecentV2(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	req := s.cloudPage(payload, false)
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupCloud, "/api/cm/getrecentv2", 12506, req, cloudRetryQuery(payload))
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12506); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CloudService) GetOldV2(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupCloud, "/api/cm/getoldv2", 12507, s.cloudPage(payload, false), cloudRetryQuery(payload))
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12507); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CloudService) RangeGetV2(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupCloud, "/api/cm/rgetv2", 12508, s.cloudPage(payload, true), cloudRetryQuery(payload))
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12508); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// FetchRecentV2 calls /api/cm/getrecentv2 (cmd 12506) using structured
// CloudHistoryReq parameters and returns a decoded CloudHistoryPage.
func (s *CloudService) FetchRecentV2(ctx context.Context, req CloudHistoryReq) (CloudHistoryPage, error) {
	raw, err := s.GetRecentV2(ctx, req.toPayload(false))
	if err != nil {
		return CloudHistoryPage{}, err
	}
	return ParseCloudHistoryPage(raw)
}

// FetchOldV2 calls /api/cm/getoldv2 (cmd 12507) using structured
// CloudHistoryReq parameters and returns a decoded CloudHistoryPage.
func (s *CloudService) FetchOldV2(ctx context.Context, req CloudHistoryReq) (CloudHistoryPage, error) {
	raw, err := s.GetOldV2(ctx, req.toPayload(false))
	if err != nil {
		return CloudHistoryPage{}, err
	}
	return ParseCloudHistoryPage(raw)
}

// FetchRangeV2 calls /api/cm/rgetv2 (cmd 12508) using structured
// CloudHistoryReq parameters and returns a decoded CloudHistoryPage.
func (s *CloudService) FetchRangeV2(ctx context.Context, req CloudHistoryReq) (CloudHistoryPage, error) {
	raw, err := s.RangeGetV2(ctx, req.toPayload(true))
	if err != nil {
		return CloudHistoryPage{}, err
	}
	return ParseCloudHistoryPage(raw)
}

func (s *CloudService) GetPath(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	req := map[string]any{"reverse": 0}
	maps.Copy(req, payload)
	// getCloudThread and getCloudMessagePath share a route but have different arguments.
	var headers map[string]string
	if req["ownerId"] != nil || req["cliMsgId"] != nil {
		headers = map[string]string{"nretry": "0"}
	} else {
		if req["groupId"] != nil {
			req["groupId"] = stripCloudGroupID(req["groupId"])
		}
		if req["globalMsgId"] == nil {
			req["globalMsgId"] = 0
		}
		if req["count"] == nil {
			req["count"] = 50
		}
	}
	delete(req, "nretry")
	env, err := s.client.http.SessionGetCommandHeaders(ctx, endpoints.DomainGroupCloud, "/api/cm/getpath", 12504, req, headers)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12504); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CloudService) MultiGet(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	req := map[string]any{"groupIds": payload["groupIds"]}
	env, err := s.client.http.SessionGetCommandHeaders(ctx, endpoints.DomainGroupCloud, "/api/cm/mget", 12503, req, cloudRetryHeaders(payload))
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12503); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CloudService) DownloadPC(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainGroupCloud, "/api/cm/pc/dl", 12509, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12509); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CloudService) PullMobileMsg(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFile, "/api/message/pull_mobile_msg", 12000, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12000); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CloudService) CancelPullMobileMsg(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFile, "/api/message/cancel_pull_mobile_msg", 12700, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12700); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CloudService) DeleteMobileSnapshot(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFile, "/api/message/delete_snapshot_mobile_msg", 12003, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12003); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CloudService) GetBackupMsgInfo(ctx context.Context) (json.RawMessage, error) {
	return s.GetBackupMsgInfoRetry(ctx, 0)
}

// GetBackupMsgInfoRetry queries /api/message/get_backupmsginfo (cmd 12096) with
// an explicit nretry header matching Zalo PC getBackupMsgInfo(nretry).
func (s *CloudService) GetBackupMsgInfoRetry(ctx context.Context, nretry int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	if nretry < 0 {
		nretry = 0
	}
	env, err := s.client.http.SessionGetNoParams(ctx, endpoints.DomainFile, "/api/message/get_backupmsginfo", 12096, map[string]string{"nretry": strconv.Itoa(nretry)})
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12096); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CloudService) GetCrossDB(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	_, computer, _, _ := s.client.http.Identity()
	req := map[string]any{"sync_session": payload["sync_session"], "pc_name": computer}
	if name, ok := payload["pc_name"].(string); ok && name != "" {
		req["pc_name"] = name
	}
	env, err := s.client.http.SessionGetCommandHeaders(ctx, endpoints.DomainFile, "/api/message/get_crossdb", 12412, req, cloudRetryHeaders(payload))
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12412); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// PC serializes nested sync objects before encrypting the outer request.
// A caller that already serialized the field must not get a second JSON layer.
func syncJSONField(value any) (string, error) {
	if encoded, ok := value.(string); ok {
		return encoded, nil
	}
	data, err := json.Marshal(value)
	return string(data), err
}

// Sync V2 WebSocket protocol constants matching Real Zalo PC v26.10.20:
//   - SCpg (default-login-...js@7730359): SyncType {SyncFull=0, SyncOnDemand=1},
//     DeviceType {Mobile=0, Web=1, PC=2}, DisposeReason {UserCancel=0, SyncSuccess=1, Error=2, OutDated=3}
//   - PL82 (default-login-...js@7229457): BatchType {Message=1, MetadataEmbedded=2}
//   - vuBx (default-login-...js): TaskPriority {HIGH=0, NORMAL=1, LOW=2}
//   - shared-worker.js@284439, @280216, @279449; compact-app-pc.pretty.js:711031-711042.
const (
	SyncV2TypeFull              = 0
	SyncV2TypeOnDemand          = 1
	SyncV2DeviceMobile          = 0
	SyncV2DeviceWeb             = 1
	SyncV2DevicePC              = 2
	SyncV2BatchMessage          = 1
	SyncV2BatchMetadataEmbedded = 2
	SyncV2PriorityHigh          = 0
	SyncV2PriorityNormal        = 1
	SyncV2PriorityLow           = 2
	SyncV2ProtocolVersion       = 1
	SyncV2DefaultBatchSize      = 2000
	DefaultSyncDownloadMaxBytes = int64(256 << 20) // 256 MiB
)

// SyncV2Query describes one partition query inside SyncV2BatchReq.Queries.
type SyncV2Query struct {
	Partition string `json:"partition"`
	From      int64  `json:"from"`
	To        int64  `json:"to"`
	Limit     int    `json:"limit"`
}

// SyncV2BatchReq describes the nested "req" object in WS cmd 590 (SYNC_MESSAGE.REQUEST).
type SyncV2BatchReq struct {
	Type      any           `json:"type"`
	Priority  int           `json:"priority"`
	Queries   []SyncV2Query `json:"queries"`
	BatchSize int           `json:"batchSize"`
}

// SyncV2Request is Real Zalo PC's exact WS cmd 590 (SYNC_MESSAGE.REQUEST) payload
// sent inside {"reqId": ..., "data": <SyncV2Request>}.
type SyncV2Request struct {
	SyncID     string          `json:"syncId"`
	SyncType   int             `json:"syncType"`
	EK         string          `json:"ek"`
	IK         string          `json:"ik"`
	ToDevice   int             `json:"toDevice"`
	TempKey    string          `json:"tempKey,omitempty"`
	DeviceName string          `json:"deviceName"`
	Req        *SyncV2BatchReq `json:"req,omitempty"`
	Ver        int             `json:"ver"`
	USSIdx     int             `json:"ussidx"`
}

func (s *CloudService) RequestTransferSyncV2(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	if payload["reqId"] == nil || payload["data"] == nil {
		return nil, errors.New("zalo: sync reqId and data required")
	}
	rawData := payload["data"]
	if m, ok := rawData.(map[string]any); ok {
		if _, hasSyncID := m["syncId"]; hasSyncID || m["ek"] != nil || m["ik"] != nil {
			rawData = normalizeSyncV2Inner(s.client, m)
		}
	}
	data, err := syncJSONField(rawData)
	if err != nil {
		return nil, err
	}
	req := map[string]any{"reqId": fmt.Sprint(payload["reqId"]), "data": data}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFile, "/api/transfer-sync-v2/request-sync", 12888, req, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12888); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CloudService) UploadBackupPC2Mobile(ctx context.Context, payload map[string]any, fileName string, content []byte) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	var reqPayload map[string]any
	if payload != nil {
		reqPayload = maps.Clone(payload)
		if bd, ok := reqPayload["batch_data"]; ok && bd != nil {
			encoded, err := syncJSONField(bd)
			if err != nil {
				return nil, err
			}
			reqPayload["batch_data"] = encoded
		}
	}
	if fileName == "" {
		fileName = "backup_chunk"
	}
	env, err := s.client.http.SessionPostMultipartForm(ctx, endpoints.DomainBackupPCMobile, "/api/backuppc2mb/upload", 13538, "param", reqPayload, httpclient.MultipartFile{
		AcceptChunkAck: false,
		FieldName:      "file_data",
		FileName:       fileName,
		Content:        content,
	}, 60*time.Second)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 13538); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// RequestSyncCommand sends a WebSocket sync/backup RPC command (cmds 590..592
// for SYNC_MESSAGE or cmds 630..634 for BACKUP_MSG) and awaits the matching reply.
func (s *CloudService) RequestSyncCommand(ctx context.Context, cmd uint16, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	switch cmd {
	case ws.CmdSyncMessageRequest, ws.CmdSyncMessageAckDelete, ws.CmdSyncMessageMobileWakeUp,
		630, 631, 632, 633, 634:
	default:
		return nil, fmt.Errorf("zalo: unsupported cloud sync WS command %d", cmd)
	}
	return s.client.requestSocket(ctx, cmd, payload, 15*time.Second)
}

func wrapSyncDataEnvelope(payload map[string]any) map[string]any {
	if payload == nil {
		return map[string]any{"data": map[string]any{}}
	}
	if inner, alreadyWrapped := payload["data"]; alreadyWrapped {
		out := maps.Clone(payload)
		if innerMap, ok := inner.(map[string]any); ok {
			out["data"] = maps.Clone(innerMap)
		}
		return out
	}
	return map[string]any{"data": maps.Clone(payload)}
}

func normalizeSyncV2Inner(client *Client, src map[string]any) map[string]any {
	inner := make(map[string]any, len(src)+6)
	maps.Copy(inner, src)
	if _, ok := inner["syncType"]; !ok {
		inner["syncType"] = SyncV2TypeFull
	}
	if _, ok := inner["toDevice"]; !ok {
		inner["toDevice"] = SyncV2DeviceMobile
	}
	if _, ok := inner["ver"]; !ok {
		inner["ver"] = SyncV2ProtocolVersion
	}
	if _, ok := inner["ussidx"]; !ok {
		inner["ussidx"] = 0
	}
	if devName, ok := inner["deviceName"].(string); !ok || strings.TrimSpace(devName) == "" {
		if pcName, ok := inner["pcName"].(string); ok && strings.TrimSpace(pcName) != "" {
			inner["deviceName"] = pcName
		} else if client != nil && client.http != nil {
			_, computerName, _, _ := client.http.Identity()
			if computerName != "" {
				inner["deviceName"] = computerName
			}
		}
	}
	if reqMap, ok := inner["req"].(map[string]any); ok {
		clonedReq := maps.Clone(reqMap)
		if bs, exists := clonedReq["batchSize"]; !exists || bs == nil || bs == 0 {
			clonedReq["batchSize"] = SyncV2DefaultBatchSize
		}
		inner["req"] = clonedReq
	}
	return inner
}

func normalizeSyncV2RequestEnvelope(client *Client, payload map[string]any) map[string]any {
	wrapped := wrapSyncDataEnvelope(payload)
	if innerMap, ok := wrapped["data"].(map[string]any); ok {
		wrapped["data"] = normalizeSyncV2Inner(client, innerMap)
	}
	return wrapped
}

// RequestMobileWakeUp sends WebSocket cmd 592 (SYNC_MESSAGE.REQUEST_MOBILE_WAKE_UP)
// with {"syncId": ..., "toDevice": 0} (SCpg.DeviceType.Mobile=0) to wake an
// idle/unresponsive companion mobile device on an ALREADY-CREATED Sync V2 session
// (never before cmd 590).
func (s *CloudService) RequestMobileWakeUp(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	req := make(map[string]any, len(payload)+1)
	maps.Copy(req, payload)
	if _, ok := req["toDevice"]; !ok {
		req["toDevice"] = SyncV2DeviceMobile
	}
	return s.client.requestSocket(ctx, ws.CmdSyncMessageMobileWakeUp, req, 3*time.Second)
}

// WakeUpMobileSync sends WebSocket cmd 592 ({syncId, toDevice}) for an active
// Sync V2 session when the mobile device goes idle. Negative toDevice defaults to
// SyncV2DeviceMobile (0).
func (s *CloudService) WakeUpMobileSync(ctx context.Context, syncID string, toDevice int) (json.RawMessage, error) {
	if strings.TrimSpace(syncID) == "" {
		return nil, errors.New("zalo: syncId is required")
	}
	if toDevice < 0 {
		toDevice = SyncV2DeviceMobile
	}
	return s.RequestMobileWakeUp(ctx, map[string]any{
		"syncId":   syncID,
		"toDevice": toDevice,
	})
}

// RequestSyncMessage sends WebSocket cmd 590 (SYNC_MESSAGE.REQUEST) with the
// Zalo PC {"data": ...} envelope, populating missing Sync V2 defaults
// (syncType=0 SyncFull, toDevice=0 Mobile, deviceName, ver=1, ussidx=0).
func (s *CloudService) RequestSyncMessage(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	return s.client.requestSocket(ctx, ws.CmdSyncMessageRequest, normalizeSyncV2RequestEnvelope(s.client, payload), 10*time.Second)
}

// RequestSyncV2Message sends a strongly-typed Real Zalo PC WS cmd 590
// (SYNC_MESSAGE.REQUEST) payload with Curve25519 ek/ik, syncType, toDevice,
// deviceName, req, ver=1, and ussidx.
func (s *CloudService) RequestSyncV2Message(ctx context.Context, req SyncV2Request) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	if strings.TrimSpace(req.SyncID) == "" {
		return nil, errors.New("zalo: syncId is required")
	}
	if req.SyncType < 0 {
		req.SyncType = SyncV2TypeFull
	}
	if req.ToDevice < 0 {
		req.ToDevice = SyncV2DeviceMobile
	}
	if req.Ver <= 0 {
		req.Ver = SyncV2ProtocolVersion
	}
	if strings.TrimSpace(req.DeviceName) == "" {
		_, computerName, _, _ := s.client.http.Identity()
		req.DeviceName = computerName
	}
	if req.Req != nil && req.Req.BatchSize <= 0 {
		cloned := *req.Req
		cloned.BatchSize = SyncV2DefaultBatchSize
		req.Req = &cloned
	}
	return s.client.requestSocket(ctx, ws.CmdSyncMessageRequest, map[string]any{"data": req}, 10*time.Second)
}

// AckDeleteSyncSession sends WebSocket cmd 591 (SYNC_MESSAGE.ACK_DELETE_SYNC_SESSION)
// with the Zalo PC {"data": {"syncId", "toDevice", "reason"}} envelope to
// acknowledge and dispose a Sync V2 session.
func (s *CloudService) AckDeleteSyncSession(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	wrapped := wrapSyncDataEnvelope(payload)
	if innerMap, ok := wrapped["data"].(map[string]any); ok {
		if _, hasToDevice := innerMap["toDevice"]; !hasToDevice {
			innerMap["toDevice"] = SyncV2DeviceMobile
		}
	}
	return s.client.requestSocket(ctx, ws.CmdSyncMessageAckDelete, wrapped, 3*time.Second)
}

// DisposeSyncV2Session sends WebSocket cmd 591 (SYNC_MESSAGE.ACK_DELETE_SYNC_SESSION)
// with explicit syncId, toDevice (0=Mobile when <0), and optional reason.
func (s *CloudService) DisposeSyncV2Session(ctx context.Context, syncID string, toDevice int, reason any) (json.RawMessage, error) {
	if strings.TrimSpace(syncID) == "" {
		return nil, errors.New("zalo: syncId is required")
	}
	if toDevice < 0 {
		toDevice = SyncV2DeviceMobile
	}
	data := map[string]any{
		"syncId":   syncID,
		"toDevice": toDevice,
	}
	if reason != nil {
		data["reason"] = reason
	}
	return s.AckDeleteSyncSession(ctx, data)
}

// RequestSyncV2 sends Real Zalo PC's primary Sync V2 WebSocket request
// (WS cmd 590, SYNC_MESSAGE.REQUEST). Per Real Zalo PC v26.10.20, cmd 590 is
// sent FIRST to create the session; cmd 592 (RequestMobileWakeUp /
// WakeUpMobileSync) is NOT called before cmd 590 and is reserved for waking an
// idle mobile device on an existing session.
//
// The wakePayload parameter is retained for backward signature compatibility;
// if syncPayload omits syncId while wakePayload supplies one, syncId is copied.
func (s *CloudService) RequestSyncV2(ctx context.Context, wakePayload map[string]any, syncPayload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	effectiveSync := make(map[string]any, len(syncPayload)+1)
	maps.Copy(effectiveSync, syncPayload)
	if _, hasSyncID := effectiveSync["syncId"]; !hasSyncID && wakePayload != nil {
		if id, ok := wakePayload["syncId"]; ok && id != nil {
			effectiveSync["syncId"] = id
		}
	}
	return s.RequestSyncMessage(ctx, effectiveSync)
}

// DownloadAuthenticated downloads a sync or backup payload URL (such as
// syncmsgmb syncmsg_info.url or transfer_sync2 upload_batch.msgUrl) using the
// client's authenticated cookie jar and Zalo PC headers. If maxBytes <= 0,
// DefaultSyncDownloadMaxBytes (256 MiB) is enforced.
func (s *CloudService) DownloadAuthenticated(ctx context.Context, rawURL string, maxBytes int64) ([]byte, error) {
	return s.DownloadAuthenticatedProgress(ctx, rawURL, maxBytes, nil)
}

// DownloadAuthenticatedProgress reports (received, total) on the downloading
// goroutine. total is zero when a reliable decoded length is unavailable.
func (s *CloudService) DownloadAuthenticatedProgress(ctx context.Context, rawURL string, maxBytes int64, progress func(received, total int64)) ([]byte, error) {
	if s == nil || s.client == nil || s.client.http == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	if strings.TrimSpace(rawURL) == "" {
		return nil, errors.New("zalo: download URL is required")
	}
	if maxBytes <= 0 {
		maxBytes = DefaultSyncDownloadMaxBytes
	}
	return s.client.http.DownloadRawProgress(ctx, rawURL, maxBytes, 5*time.Minute, progress)
}

func (s *CloudService) SyncMediaAction(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	if payload["syncList"] == nil {
		return nil, errors.New("zalo: syncList required")
	}
	data, err := syncJSONField(payload["syncList"])
	if err != nil {
		return nil, err
	}
	req := map[string]any{"syncList": data, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainSyncAction, "/api/sync_action/media", 16213, req, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 16213); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *TranslateService) GetSetting(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: translate service is unavailable")
	}
	env, err := s.client.http.SessionGetNoParams(ctx, endpoints.DomainAIFeatures, "/api/aifeatures/translate/v1/setting", 13395, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 13395); err != nil {
		var apiErr *APIError
		if errors.As(err, &apiErr) && apiErr.ErrorCode == 212 {
			return json.RawMessage("{}"), nil
		}
		return nil, err
	}
	return env.Data, nil
}

func (s *TranslateService) UpdateSetting(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: translate service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainAIFeatures, "/api/aifeatures/translate/v1/setting", 13396, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 13396); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *TranslateService) Manual(ctx context.Context, text string, srcLang string, tgtLang string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: translate service is unavailable")
	}
	payload := map[string]any{
		"reqId":   fmt.Sprintf("%d", time.Now().UnixMilli()),
		"srcLang": srcLang,
		"desLang": tgtLang,
		"msg":     map[string]any{"text": text},
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainAIFeatures, "/api/aifeatures/translate/v1/manual", 13397, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 13397); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *TranslateService) Auto(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: translate service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainAIFeatures, "/api/aifeatures/translate/v1/auto", 13398, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 13398); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *TranslateService) Suggest(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: translate service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainAIFeatures, "/api/aifeatures/translate/v1/suggest", 13399, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 13399); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *TranslateService) VoiceToText(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: translate service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainAIFeatures, "/api/aifeatures/voice2text", 13394, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 13394); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *SettingService) GetMe(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: setting service is unavailable")
	}
	env, err := s.client.http.SessionGetNoParams(ctx, endpoints.DomainAuth, "/api/setting/me", 12113, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12113); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *SettingService) Update(ctx context.Context, key string, value any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: setting service is unavailable")
	}
	payload := map[string]any{key: value}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainAuth, "/api/setting/update", 12033, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12033); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *SettingService) Rating(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: setting service is unavailable")
	}
	version, kind, _ := s.client.registry.Versions()
	fields := map[string]string{"type": strconv.Itoa(kind), "client_version": strconv.Itoa(version), "imei": identityIMEI(s.client), "comment": ""}
	for _, key := range []string{"question_id", "rating", "comment", "imei"} {
		if v := payload[key]; v != nil {
			fields[key] = fmt.Sprint(v)
		}
	}
	env, err := s.client.http.GetPlainSigned(ctx, endpoints.DomainAuth, "/api/setting/rating", "", fields)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12110); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *SettingService) SendFeedback(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: setting service is unavailable")
	}
	version, kind, _ := s.client.registry.Versions()
	description, ok := payload["description"].(string)
	if !ok {
		return nil, errors.New("zalo: feedback description required")
	}
	fields := map[string]string{"zpw_ver": strconv.Itoa(version), "zpw_type": strconv.Itoa(kind), "description": description}
	env, err := s.client.http.PostPlainForm(ctx, endpoints.DomainAuth, "/api/feedback", 11172, fields)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11172); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *SettingService) ListRecentSearch(ctx context.Context) (json.RawMessage, error) {
	return s.ListRecentSearchAt(ctx, 0)
}

// ListRecentSearchAt requests changes relative to a server-issued version.
// It is independent of the version of locally cached UI data.
func (s *SettingService) ListRecentSearchAt(ctx context.Context, version int64) (json.RawMessage, error) {
	if version < 0 {
		return nil, errors.New("zalo: negative recent search version")
	}
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: setting service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainRecentSearch, "/api/recentsearch/list", 12125, map[string]any{"version": version, "imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12125); err != nil {
		var apiErr *APIError
		if errors.As(err, &apiErr) && apiErr.ErrorCode == 212 {
			return json.RawMessage("{}"), nil
		}
		return nil, err
	}
	return env.Data, nil
}

func (s *SettingService) UpdateRecentSearch(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: setting service is unavailable")
	}
	req := map[string]any{"imei": identityIMEI(s.client)}
	maps.Copy(req, payload)
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainRecentSearch, "/api/recentsearch/update", 12126, req, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12126); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *SettingService) GetSeasonalSetting(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: setting service is unavailable")
	}
	env, err := s.client.http.SessionGetNoParams(ctx, endpoints.DomainAuth, "/api/login/setting", 11329, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11329); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *SettingService) GetBannerInfo(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: setting service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainBanner, "/api/banner/v1/info", 16181, map[string]any{"imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 16181); err != nil {
		return nil, err
	}
	return env.Data, nil
}
