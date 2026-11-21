package zalo

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/kami2k1/zalo-api/internal/endpoints"
)

type StickerService struct {
	client *Client
}

func (s *StickerService) ListCategories(ctx context.Context, oid int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	payload := map[string]any{"oid": oid}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/sticker/category/list", 11155, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11155); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) ListCategoriesV2(ctx context.Context, version int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	payload := map[string]any{"version": version}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/sticker/category/list/v2", 12020, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12020); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) GetCategoryDetail(ctx context.Context, cateID int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	payload := map[string]any{"cid": cateID}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/sticker/category/detail", 11156, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11156); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) GetDetail(ctx context.Context, stickerID int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	payload := map[string]any{"sid": stickerID}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/sticker/sticker_detail", 11279, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11279); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) GetCategoryStickerDetail(ctx context.Context, cateID int, stickerID int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	payload := map[string]any{"cid": cateID, "sid": stickerID}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/sticker/category/sticker_detail", 11284, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11284); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) Search(ctx context.Context, keyword string, page int, count int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	if page <= 0 {
		page = 1
	}
	if count <= 0 {
		count = 30
	}
	payload := map[string]any{
		"keyword": keyword, "page": page, "count": count,
		"limit": count, "srcType": 0, "imei": identityIMEI(s.client),
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/sticker/search", 11747, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11747); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) ListRecommended(ctx context.Context) (json.RawMessage, error) {
	return s.GetSuggestion(ctx, "")
}

func (s *StickerService) SuggestKeywords(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/sticker/suggest/keywords", 11740, map[string]any{"imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11740); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) SuggestStickers(ctx context.Context, keyword string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	payload := map[string]any{"keyword": keyword, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/sticker/suggest/stickers", 11741, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11741); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) GetSuggestion(ctx context.Context, keyword string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	payload := map[string]any{"imei": identityIMEI(s.client)}
	if keyword != "" {
		payload["keyword"] = keyword
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/sticker/suggestion", 11751, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11751); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) ListAIStickers(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/sticker/ai/list", 12190, map[string]any{}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12190); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) ListPersonalized(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/sticker/personalized/list", 11745, map[string]any{"imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11745); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) UpdatePersonalized(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/sticker/personalized/update", 11746, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11746); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) ListEffects(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/effects", 11742, map[string]any{}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11742); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) GetEffect(ctx context.Context, effectID int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/effect/get", 11743, map[string]any{"id": effectID}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11743); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) TenorMapping(ctx context.Context, tenorIDs []string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/sticker/tenor/mapping", 12015, map[string]any{"ids": tenorIDs, "imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12015); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) GuggyDefault(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/guggy/default", 11749, map[string]any{}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11749); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) GuggySearch(ctx context.Context, keyword string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/guggy/search", 11750, map[string]any{"keyword": keyword}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11750); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) GiphyCategories(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/giphy/cates", 11294, map[string]any{}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11294); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) GiphyGIFs(ctx context.Context, categoryID string, page int, count int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	payload := map[string]any{"cate_id": categoryID, "cid": categoryID, "offset": page, "limit": count, "page": page, "count": count}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/giphy/gifs", 11295, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11295); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) GiphyTrending(ctx context.Context, page int, count int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	payload := map[string]any{"offset": page, "limit": count, "page": page, "count": count, "imei": identityIMEI(s.client)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/giphy/trending", 11296, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11296); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) GiphySearch(ctx context.Context, keyword string, page int, count int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	payload := map[string]any{"keyword": keyword, "offset": page, "limit": count, "page": page, "count": count}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/giphy/search", 11297, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11297); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) GiphyDicts(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/giphy/dicts", 11298, map[string]any{}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11298); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *StickerService) GiphyGIFsByDict(ctx context.Context, dictID string, page int, count int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	payload := map[string]any{"dic_id": dictID, "did": dictID, "offset": page, "limit": count, "page": page, "count": count}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/giphy/gifsbydict", 11299, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11299); err != nil {
		return nil, err
	}
	return env.Data, nil
}
