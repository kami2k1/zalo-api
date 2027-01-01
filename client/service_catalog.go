package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/internal/httpclient"
)

type CatalogService struct {
	client *Client
}

type TransferService struct {
	client *Client
}

type CatalogListReq struct {
	Limit       int
	Page        int
	LastProduct int64
}

type ProductListReq struct {
	CatalogID   string
	Limit       int
	Page        int
	Version     int
	LastProduct int64
}

type ProductReq struct {
	ProductID    string
	CatalogID    string
	ProductName  string
	Price        string
	Description  string
	Photos       []string
	CurrencyUnit string
	CreateTime   int64
}

func (s *CatalogService) ListCatalogs(ctx context.Context, req CatalogListReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: catalog service is unavailable")
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}
	lastProd := req.LastProduct
	if lastProd == 0 {
		lastProd = -1
	}
	payload := map[string]any{
		"version_list_catalog": 0,
		"limit":                limit,
		"last_product_id":      lastProd,
		"page":                 req.Page,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainCatalog, "/api/prodcatalog/catalog/list", 12038, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12038); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CatalogService) CreateCatalog(ctx context.Context, name string, photo string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: catalog service is unavailable")
	}
	payload := map[string]any{"catalog_name": name, "catalog_photo": photo}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainCatalog, "/api/prodcatalog/catalog/create", 12073, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12073); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CatalogService) UpdateCatalog(ctx context.Context, catalogID string, name string, photo string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: catalog service is unavailable")
	}
	payload := map[string]any{"catalog_id": catalogID, "catalog_name": name, "catalog_photo": photo}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainCatalog, "/api/prodcatalog/catalog/update", 12078, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12078); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CatalogService) DeleteCatalog(ctx context.Context, catalogID string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: catalog service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainCatalog, "/api/prodcatalog/catalog/delete", 12079, map[string]any{"catalog_id": catalogID}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12079); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CatalogService) RegisterCatalog(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: catalog service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainCatalog, "/api/prodcatalog/catalog/register", 12031, map[string]any{"enable": 1}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12031); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CatalogService) ListProducts(ctx context.Context, req ProductListReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: catalog service is unavailable")
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 100
	}
	lastProd := req.LastProduct
	if lastProd == 0 {
		lastProd = -1
	}
	payload := map[string]any{
		"catalog_id":      req.CatalogID,
		"limit":           limit,
		"version_catalog": req.Version,
		"last_product_id": fmt.Sprint(lastProd),
		"page":            req.Page,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainCatalog, "/api/prodcatalog/product/list", 12039, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12039); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// ViewProduct retains catalogID for compatibility. The PC endpoint only accepts a product ID.
func (s *CatalogService) ViewProduct(ctx context.Context, productID string, catalogID string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: catalog service is unavailable")
	}
	payload := map[string]any{"product_id": productID}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainCatalog, "/api/prodcatalog/product/view", 12057, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12057); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CatalogService) CreateProduct(ctx context.Context, req ProductReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: catalog service is unavailable")
	}
	unit := req.CurrencyUnit
	if unit == "" {
		unit = "₫"
	}
	ct := req.CreateTime
	if ct == 0 {
		ct = time.Now().UnixMilli()
	}
	photos := req.Photos
	if photos == nil {
		photos = []string{}
	}
	payload := map[string]any{
		"product_name":   req.ProductName,
		"price":          req.Price,
		"description":    req.Description,
		"product_photos": photos,
		"catalog_id":     req.CatalogID,
		"currency_unit":  unit,
		"create_time":    ct,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainCatalog, "/api/prodcatalog/product/create", 12040, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12040); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CatalogService) UpdateProduct(ctx context.Context, req ProductReq) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: catalog service is unavailable")
	}
	unit := req.CurrencyUnit
	if unit == "" {
		unit = "₫"
	}
	ct := req.CreateTime
	if ct == 0 {
		ct = time.Now().UnixMilli()
	}
	photos := req.Photos
	if photos == nil {
		photos = []string{}
	}
	payload := map[string]any{
		"product_id":     req.ProductID,
		"product_name":   req.ProductName,
		"price":          req.Price,
		"description":    req.Description,
		"product_photos": photos,
		"catalog_id":     req.CatalogID,
		"currency_unit":  unit,
		"create_time":    ct,
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainCatalog, "/api/prodcatalog/product/update", 12041, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12041); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CatalogService) DeleteProduct(ctx context.Context, productID string, catalogID string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: catalog service is unavailable")
	}
	payload := map[string]any{"product_id": productID, "catalog_id": catalogID}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainCatalog, "/api/prodcatalog/product/delete", 12042, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12042); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CatalogService) MultiDeleteProducts(ctx context.Context, productIDs []string, catalogID string) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: catalog service is unavailable")
	}
	payload := map[string]any{"product_ids": productIDs, "catalog_id": catalogID}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainCatalog, "/api/prodcatalog/product/mdelete", 12127, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12127); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *CatalogService) UploadProductPhoto(ctx context.Context, fileName string, content []byte) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: catalog service is unavailable")
	}
	payload := map[string]any{
		"totalChunk": 1,
		"fileName":   fileName,
		"clientId":   fmt.Sprintf("%d", time.Now().UnixMilli()),
		"totalSize":  len(content),
		"imei":       identityIMEI(s.client),
		"chunkId":    1,
	}
	env, err := s.client.http.SessionPostMultipart(ctx, endpoints.DomainFile, "/api/product/upload/photo", payload, nil, httpclient.MultipartFile{
		AcceptChunkAck: true,
		FieldName:      "chunkContent",
		FileName:       fileName,
		Content:        content,
	})
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 12036); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *TransferService) SendCard(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: transfer service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainZInstantMsg, "/api/transfer/card", 15220, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 15220); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *TransferService) CreateAccount(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: transfer service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainZInstantMsg, "/api/transfer/create", 15306, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 15306); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *TransferService) UpdateAccount(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: transfer service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainZInstantMsg, "/api/transfer/update", 15307, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 15307); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *TransferService) DeleteAccount(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: transfer service is unavailable")
	}
	env, err := s.client.http.SessionPostCommand(ctx, endpoints.DomainZInstantMsg, "/api/transfer/delete", 15308, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 15308); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *TransferService) GetConfig(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: transfer service is unavailable")
	}
	env, err := s.client.http.SessionGetNoParams(ctx, endpoints.DomainZInstantMsg, "/api/transfer/conf", 15309, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 15309); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *TransferService) ListAccounts(ctx context.Context) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: transfer service is unavailable")
	}
	env, err := s.client.http.SessionGetCommand(ctx, endpoints.DomainZInstantMsg, "/api/transfer/list", 15298, map[string]any{"page": 0, "limit": 10}, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 15298); err != nil {
		return nil, err
	}
	return env.Data, nil
}
