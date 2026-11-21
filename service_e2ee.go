package zalo

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/kami2k1/zalo-api/internal/endpoints"
)

type E2EEService struct {
	client *Client
}

func (s *E2EEService) SendMessage(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postChatE2EE(ctx, "/api/e2ee/pc/message/sms", 16000, payload)
}

func (s *E2EEService) RequestMessage(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postChatE2EE(ctx, "/api/e2ee/pc/message/sticker", 16001, payload)
}

func (s *E2EEService) UpgradeStatus(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postChatE2EE(ctx, "/api/e2ee/pc/message/link", 16002, payload)
}

func (s *E2EEService) SendMessageV2(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postChatE2EE(ctx, "/api/e2ee/pc/message/quote", 16003, payload)
}

func (s *E2EEService) GetKey(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postChatE2EE(ctx, "/api/e2ee/pc/message/photo", 16004, payload)
}

func (s *E2EEService) SubmitKey(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postChatE2EE(ctx, "/api/e2ee/pc/message/file", 16005, payload)
}

func (s *E2EEService) MGetKey(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postChatE2EE(ctx, "/api/e2ee/pc/message/contact", 16006, payload)
}

func (s *E2EEService) MGetPreKeyIDs(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postChatE2EE(ctx, "/api/e2ee/pc/message/undo", 16007, payload)
}

func (s *E2EEService) UpdateChainInfo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postChatE2EE(ctx, "/api/e2ee/pc/message/multi_undo", 16008, payload)
}

func (s *E2EEService) UpdateKeyStore(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postChatE2EE(ctx, "/api/e2ee/pc/message/delete", 16009, payload)
}

func (s *E2EEService) DeleteChatFlow(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postChatE2EE(ctx, "/api/e2ee/pc/message/deleteconver", 16010, payload)
}

func (s *E2EEService) VerifySession(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postChatE2EE(ctx, "/api/e2ee/pc/message/gif", 16011, payload)
}

func (s *E2EEService) AckVerifySession(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postChatE2EE(ctx, "/api/e2ee/pc/message/forward", 16012, payload)
}

func (s *E2EEService) GetMediaRecent(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postChatE2EE(ctx, "/api/e2ee/pc/t/message/delivered", 16200, payload)
}

func (s *E2EEService) UpdateMediaInfo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postChatE2EE(ctx, "/api/e2ee/pc/t/message/seen", 16201, payload)
}

func (s *E2EEService) GroupSendMessage(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postGroupE2EE(ctx, "/api/e2ee/pc/group/sms", 16100, payload)
}

func (s *E2EEService) GroupSendMessageV2(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postGroupE2EE(ctx, "/api/e2ee/pc/group/sticker", 16101, payload)
}

func (s *E2EEService) GroupUpdateConfig(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postGroupE2EE(ctx, "/api/e2ee/pc/group/link", 16102, payload)
}

func (s *E2EEService) GroupGetConfig(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postGroupE2EE(ctx, "/api/e2ee/pc/group/quote", 16103, payload)
}

func (s *E2EEService) GroupCheckMember(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postGroupE2EE(ctx, "/api/e2ee/pc/group/photo", 16104, payload)
}

func (s *E2EEService) GroupGetSenderKey(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postGroupE2EE(ctx, "/api/e2ee/pc/group/file", 16105, payload)
}

func (s *E2EEService) GroupSubmitSenderKey(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postGroupE2EE(ctx, "/api/e2ee/pc/group/contact", 16106, payload)
}

func (s *E2EEService) GroupRequestSenderKey(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postGroupE2EE(ctx, "/api/e2ee/pc/group/undoMsg", 16107, payload)
}

func (s *E2EEService) GroupUpdateChainInfo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postGroupE2EE(ctx, "/api/e2ee/pc/group/multiUndoMsg", 16108, payload)
}

func (s *E2EEService) GroupDeleteFlow(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postGroupE2EE(ctx, "/api/e2ee/pc/group/deleteMsg", 16109, payload)
}

func (s *E2EEService) GroupInvite(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postGroupE2EE(ctx, "/api/e2ee/pc/group/deleteConv", 16110, payload)
}

func (s *E2EEService) GroupJoinLink(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postGroupE2EE(ctx, "/api/e2ee/pc/group/mention", 16111, payload)
}

func (s *E2EEService) GroupJoinInvBox(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postGroupE2EE(ctx, "/api/e2ee/pc/group/forward", 16112, payload)
}

func (s *E2EEService) GroupApprovePending(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postGroupE2EE(ctx, "/api/e2ee/pc/group/gif", 16113, payload)
}

func (s *E2EEService) GroupGetMediaRecent(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postGroupE2EE(ctx, "/api/e2ee/pc/t/group/delivered", 16203, payload)
}

func (s *E2EEService) GroupUpdateMediaInfo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.postGroupE2EE(ctx, "/api/e2ee/pc/t/group/seen", 16204, payload)
}

func (s *E2EEService) SendWSSignal(ctx context.Context, cmd uint16, subCmd uint8, payload any) error {
	if s == nil || s.client == nil || s.client.Raw == nil {
		return errors.New("zalo: e2ee service is unavailable")
	}
	return s.client.Raw.SendWS(ctx, 1, cmd, subCmd, payload)
}

func (s *E2EEService) getChatE2EE(ctx context.Context, path string, cmd int, payload map[string]any) (json.RawMessage, error) {
	return s.doE2EE(ctx, endpoints.DomainChatE2EE, true, path, cmd, payload)
}

func (s *E2EEService) postChatE2EE(ctx context.Context, path string, cmd int, payload map[string]any) (json.RawMessage, error) {
	return s.doE2EE(ctx, endpoints.DomainChatE2EE, false, path, cmd, payload)
}

func (s *E2EEService) getGroupE2EE(ctx context.Context, path string, cmd int, payload map[string]any) (json.RawMessage, error) {
	return s.doE2EE(ctx, endpoints.DomainGroupE2EE, true, path, cmd, payload)
}

func (s *E2EEService) postGroupE2EE(ctx context.Context, path string, cmd int, payload map[string]any) (json.RawMessage, error) {
	return s.doE2EE(ctx, endpoints.DomainGroupE2EE, false, path, cmd, payload)
}

func (s *E2EEService) doE2EE(ctx context.Context, domain string, isGet bool, path string, cmd int, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: e2ee service is unavailable")
	}
	if payload == nil {
		payload = map[string]any{}
	}
	if isGet {
		env, err := s.client.http.SessionGetCommand(ctx, domain, path, cmd, payload, nil)
		if err != nil {
			return nil, err
		}
		if err := checkEnvelope(env, cmd); err != nil {
			return nil, err
		}
		return env.Data, nil
	}
	env, err := s.client.http.SessionPostCommand(ctx, domain, path, cmd, payload, nil)
	if err != nil {
		return nil, err
	}
	if err := checkEnvelope(env, cmd); err != nil {
		return nil, err
	}
	return env.Data, nil
}
