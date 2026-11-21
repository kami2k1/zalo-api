package zalo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/internal/httpclient"
)

type CloudService struct {
	client *Client
}

type TranslateService struct {
	client *Client
}

type SettingService struct {
	client *Client
}

func (s *CloudService) GetRecentV2(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	req := make(map[string]any, len(payload)+6)
	for k, v := range payload {
		req[k] = v
	}
	if req["globalMsgId"] == nil {
		req["globalMsgId"] = "0"
	}
	if req["count"] == nil {
		req["count"] = 50
	}
	if req["msgIds"] == nil {
		req["msgIds"] = []any{}
	}
	if req["imei"] == nil {
		req["imei"] = identityIMEI(s.client)
	}
	if req["src"] == nil {
		req["src"] = -1
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupCloud, "/api/cm/getrecentv2", 12506, req, nil)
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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupCloud, "/api/cm/getoldv2", 12507, payload, nil)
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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupCloud, "/api/cm/rgetv2", 12508, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12508); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CloudService) GetPath(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupCloud, "/api/cm/getpath", 12504, payload, nil)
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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainGroupCloud, "/api/cm/mget", 12503, payload, nil)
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
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	return s.client.Transfer.GetConfig(ctx)
}

func (s *CloudService) GetCrossDB(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFile, "/api/message/get_crossdb", 12412, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12412); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CloudService) RequestTransferSyncV2(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainFile, "/api/transfer-sync-v2/request-sync", 12888, payload, nil)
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
	env, err := s.client.http.SessionPostMultipart(ctx, endpoints.DomainBackupPCMobile, "/api/backuppc2mb/upload", payload, nil, httpclient.MultipartFile{
		FieldName: "chunkContent",
		FileName:  fileName,
		Content:   content,
	})
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 13538); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CloudService) SyncMediaAction(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: cloud service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainSyncAction, "/api/sync_action/media", 16213, payload, nil)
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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainAIFeatures, "/api/aifeatures/translate/v1/setting", 13395, map[string]any{}, nil)
	if err != nil {
		if strings.Contains(err.Error(), "error_code=212") {
			return json.RawMessage("{}"), nil
		}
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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainAuth, "/api/setting/me", 12113, map[string]any{}, nil)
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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainAuth, "/api/setting/rating", 12110, payload, nil)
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
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainAuth, "/api/feedback", 11172, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11172); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *SettingService) ListRecentSearch(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: setting service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainRecentSearch, "/api/recentsearch/list", 12125, map[string]any{"version": 0, "imei": identityIMEI(s.client)}, nil)
	if err != nil {
		if strings.Contains(err.Error(), "error_code=212") {
			return json.RawMessage("{}"), nil
		}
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
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainRecentSearch, "/api/recentsearch/update", 12126, payload, nil)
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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainAuth, "/api/login/setting", 11329, map[string]any{}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11329); err != nil {
		return nil, err
	}
	return env.Data, nil
}
