package client

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/kami2k1/zalo-api/internal/httpclient"
)

type RawService struct {
	client *Client
}

func (s *RawService) Get(ctx context.Context, domainType string, path string, params any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: raw service is unavailable")
	}
	env, err := s.client.http.SessionGet(ctx, domainType, path, params, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 0); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *RawService) Post(ctx context.Context, domainType string, path string, params any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: raw service is unavailable")
	}
	env, err := s.client.http.SessionPost(ctx, domainType, path, params, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 0); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *RawService) PostMultipart(ctx context.Context, domainType string, path string, params any, fieldName string, fileName string, content []byte) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: raw service is unavailable")
	}
	env, err := s.client.http.SessionPostMultipart(ctx, domainType, path, params, nil, httpclient.MultipartFile{
		FieldName: fieldName,
		FileName:  fileName,
		Content:   content,
	})
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 0); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *RawService) PreAuth(ctx context.Context, method string, path string, signAction string, params map[string]any, plain bool) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: raw service is unavailable")
	}
	env, err := s.client.http.PreAuthRequest(ctx, method, path, signAction, params, plain)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, 0); err != nil {
		return nil, err
	}
	return env.Data, nil
}

func (s *RawService) SendWS(ctx context.Context, version uint8, cmd uint16, subCmd uint8, payload any) error {
	if s == nil || s.client == nil {
		return errors.New("zalo: raw service is unavailable")
	}
	s.client.mu.RLock()
	conn := s.client.socket
	s.client.mu.RUnlock()
	if conn == nil {
		return errors.New("zalo: WebSocket is not connected")
	}
	return conn.SendVersion(ctx, version, cmd, subCmd, payload)
}
