package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strconv"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/model"
)

type StickerService struct {
	client *Client
}

// ListCategories encrypts zero bytes. The oid parameter is retained for compatibility.
func (s *StickerService) ListCategories(ctx context.Context, oid int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/sticker/category/list", 11155, "", nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11155); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// ListCategoriesV2 encrypts zero bytes. The version parameter is retained for compatibility.
func (s *StickerService) ListCategoriesV2(ctx context.Context, version int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/sticker/category/list/v2", 12020, "", nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12020); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetCategoryDetail queries /api/message/sticker/category/detail (cmd 11156),
// which returns sticker category metadata (name, desc, iconUrl, totalImage,
// status, type, version, isHidden). Use GetCategoryStickerDetail (cmd 11284)
// to fetch the full sticker items for a category.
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

// GetCategoryInfo calls GetCategoryDetail (cmd 11156) and decodes the category
// metadata into a typed model.StickerCategory.
func (s *StickerService) GetCategoryInfo(ctx context.Context, cateID int) (*model.StickerCategory, error) {
	raw, err := s.GetCategoryDetail(ctx, cateID)
	if err != nil {
		return nil, err
	}
	data, err := responseData(raw)
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		var list []model.StickerCategory
		if err := json.Unmarshal(trimmed, &list); err != nil {
			return nil, fmt.Errorf("zalo: decode sticker category list: %w", err)
		}
		if len(list) == 0 {
			return nil, errors.New("zalo: sticker category not found")
		}
		return &list[0], nil
	}
	var cat model.StickerCategory
	if err := json.Unmarshal(trimmed, &cat); err != nil {
		return nil, fmt.Errorf("zalo: decode sticker category: %w", err)
	}
	return &cat, nil
}

// GetDetail queries /api/message/sticker/sticker_detail (cmd 11279) for a
// single sticker's full metadata including animation fields (totalFrames,
// duration, ext, fkey, effectId, stickerSpriteUrl, stickerWebpUrl, stickerGifUrl).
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

// GetDetailItem calls GetDetail (cmd 11279) and decodes the response into a
// typed model.StickerItem preserving all upstream animation metadata fields.
func (s *StickerService) GetDetailItem(ctx context.Context, stickerID int) (*model.StickerItem, error) {
	raw, err := s.GetDetail(ctx, stickerID)
	if err != nil {
		return nil, err
	}
	data, err := responseData(raw)
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		var list []model.StickerItem
		if err := json.Unmarshal(trimmed, &list); err != nil {
			return nil, fmt.Errorf("zalo: decode sticker detail list: %w", err)
		}
		if len(list) == 0 {
			return nil, errors.New("zalo: sticker detail is empty")
		}
		return &list[0], nil
	}
	var item model.StickerItem
	if err := json.Unmarshal(trimmed, &item); err != nil {
		return nil, fmt.Errorf("zalo: decode sticker detail: %w", err)
	}
	return &item, nil
}

// GetCategoryStickerDetail queries /api/message/sticker/category/sticker_detail
// (cmd 11284) which returns the full sticker item array for a category
// (including totalFrames, duration, ext, effectId, stickerSpriteUrl,
// stickerWebpUrl, stickerGifUrl). The PC endpoint does not use stickerID.
func (s *StickerService) GetCategoryStickerDetail(ctx context.Context, cateID int, stickerID int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	payload := map[string]any{"cid": strconv.Itoa(cateID)}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/sticker/category/sticker_detail", 11284, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11284); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// GetCategoryStickers calls GetCategoryStickerDetail (cmd 11284) and decodes
// the category's sticker items into typed []model.StickerItem.
func (s *StickerService) GetCategoryStickers(ctx context.Context, cateID int) ([]model.StickerItem, error) {
	raw, err := s.GetCategoryStickerDetail(ctx, cateID, 0)
	if err != nil {
		return nil, err
	}
	data, err := responseData(raw)
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	if trimmed[0] == '[' {
		var items []model.StickerItem
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return nil, fmt.Errorf("zalo: decode category stickers: %w", err)
		}
		return items, nil
	}
	var wrapper struct {
		Stickers []model.StickerItem `json:"stickers"`
		Data     []model.StickerItem `json:"data"`
	}
	if err := json.Unmarshal(trimmed, &wrapper); err != nil {
		return nil, fmt.Errorf("zalo: decode category stickers object: %w", err)
	}
	if len(wrapper.Stickers) > 0 {
		return wrapper.Stickers, nil
	}
	return wrapper.Data, nil
}

// Search asks for up to count results. The PC endpoint does not accept page numbers.
func (s *StickerService) Search(ctx context.Context, keyword string, page int, count int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	if count <= 0 {
		count = 10
	}
	payload := map[string]any{"keyword": keyword, "limit": count, "srcType": 0, "imei": identityIMEI(s.client)}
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
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	env, err := s.client.http.SessionGetNoParams(ctx, endpoints.DomainSticker, "/api/message/sticker/recommended", 11748, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11748); err != nil {
		return nil, err
	}
	return env.Data, nil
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
	payload := map[string]any{"keyword": keyword, "imei": identityIMEI(s.client), "gif": 1, "guggy": 0}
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
	if keyword != "" {
		return s.SuggestStickers(ctx, keyword)
	}
	payload := map[string]any{"imei": identityIMEI(s.client)}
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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/sticker/ai/list", 12190, map[string]any{"imei": identityIMEI(s.client)}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12190); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// ListPersonalized queries /api/message/sticker/personalized/list (cmd 11745),
// returning the user's ordered owned categories (cateIds), version, and hidden
// sticker IDs (removeSticker).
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

// GetPersonalized calls ListPersonalized (cmd 11745) and decodes version,
// cateIds, and removeSticker into model.PersonalizedStickers.
func (s *StickerService) GetPersonalized(ctx context.Context) (*model.PersonalizedStickers, error) {
	raw, err := s.ListPersonalized(ctx)
	if err != nil {
		return nil, err
	}
	data, err := responseData(raw)
	if err != nil {
		return nil, err
	}
	var out model.PersonalizedStickers
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("zalo: decode personalized stickers: %w", err)
	}
	return &out, nil
}

func (s *StickerService) UpdatePersonalized(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	req := map[string]any{"imei": identityIMEI(s.client)}
	maps.Copy(req, payload)
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/sticker/personalized/update", 11746, req, nil)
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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/effects", 11742, map[string]any{"effect_ids": []int{}}, nil)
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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/effect/get", 11743, map[string]any{"id": effectID, "size": 130}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11743); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// TenorMapping returns the PC mapping, which cannot be filtered by tenorIDs on the server.
func (s *StickerService) TenorMapping(ctx context.Context, tenorIDs []string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/sticker/tenor/mapping", 12015, map[string]any{"imei": identityIMEI(s.client)}, nil)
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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/guggy/default", 11749, map[string]any{"limit": 20}, nil)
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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/guggy/search", 11750, map[string]any{"keyword": keyword, "limit": 20}, nil)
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
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/giphy/cates", 11294, map[string]any{"offset": 0, "limit": 10}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11294); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// The PC API uses numeric category and dictionary IDs. Keep non-numeric
// strings intact for callers using custom sticker domains.
func giphyID(id string) any {
	if number, err := strconv.ParseUint(id, 10, 64); err == nil {
		return number
	}
	return id
}

func giphyPage(offset, limit int) map[string]any {
	if limit <= 0 {
		limit = 10
	}
	return map[string]any{"offset": offset, "limit": limit}
}

func (s *StickerService) GiphyGIFs(ctx context.Context, categoryID string, page int, count int) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: sticker service is unavailable")
	}
	payload := giphyPage(page, count)
	payload["cate_id"] = giphyID(categoryID)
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
	payload := giphyPage(page, count)
	payload["imei"] = identityIMEI(s.client)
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
	payload := giphyPage(page, count)
	payload["keyword"] = keyword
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
	payload := giphyPage(page, count)
	payload["dic_id"] = giphyID(dictID)
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainSticker, "/api/message/giphy/gifsbydict", 11299, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 11299); err != nil {
		return nil, err
	}
	return env.Data, nil
}
