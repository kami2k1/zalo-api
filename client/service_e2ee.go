package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"strconv"
	"strings"
	"time"

	"github.com/kami2k1/zalo-api/internal/endpoints"
)

type E2EEService struct {
	client *Client
}

// REST methods transport caller-prepared E2EE payloads. They do not encrypt plaintext for recipients.
func (s *E2EEService) SendMessage(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainChatE2EE, "/api/e2ee/pc/message/sms", 16000, payload)
}

func (s *E2EEService) SendSticker(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainChatE2EE, "/api/e2ee/pc/message/sticker", 16001, payload)
}

func (s *E2EEService) SendLink(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainChatE2EE, "/api/e2ee/pc/message/link", 16002, payload)
}

func (s *E2EEService) Quote(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainChatE2EE, "/api/e2ee/pc/message/quote", 16003, payload)
}

func (s *E2EEService) SendPhoto(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainChatE2EE, "/api/e2ee/pc/message/photo", 16004, payload)
}

func (s *E2EEService) SendFile(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainChatE2EE, "/api/e2ee/pc/message/file", 16005, payload)
}

func (s *E2EEService) SendContact(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainChatE2EE, "/api/e2ee/pc/message/contact", 16006, payload)
}

func (s *E2EEService) Undo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainChatE2EE, "/api/e2ee/pc/message/undo", 16007, payload)
}

func (s *E2EEService) MultiUndo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainChatE2EE, "/api/e2ee/pc/message/multi_undo", 16008, payload)
}

func (s *E2EEService) Delete(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainChatE2EE, "/api/e2ee/pc/message/delete", 16009, payload)
}

func (s *E2EEService) DeleteConversation(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainChatE2EE, "/api/e2ee/pc/message/deleteconver", 16010, payload)
}

func (s *E2EEService) SendGIF(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainChatE2EE, "/api/e2ee/pc/message/gif", 16011, payload)
}

func (s *E2EEService) Forward(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainChatE2EE, "/api/e2ee/pc/message/forward", 16012, payload)
}

func (s *E2EEService) MarkDelivered(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainChatE2EE, "/api/e2ee/pc/t/message/delivered", 16200, payload)
}

func (s *E2EEService) MarkSeen(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainChatE2EE, "/api/e2ee/pc/t/message/seen", 16201, payload)
}

func (s *E2EEService) GroupSendMessage(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainGroupE2EE, "/api/e2ee/pc/group/sms", 16100, payload)
}

func (s *E2EEService) GroupSendSticker(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainGroupE2EE, "/api/e2ee/pc/group/sticker", 16101, payload)
}

func (s *E2EEService) GroupSendLink(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainGroupE2EE, "/api/e2ee/pc/group/link", 16102, payload)
}

func (s *E2EEService) GroupQuote(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainGroupE2EE, "/api/e2ee/pc/group/quote", 16103, payload)
}

func (s *E2EEService) GroupSendPhoto(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainGroupE2EE, "/api/e2ee/pc/group/photo", 16104, payload)
}

func (s *E2EEService) GroupSendFile(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainGroupE2EE, "/api/e2ee/pc/group/file", 16105, payload)
}

func (s *E2EEService) GroupSendContact(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainGroupE2EE, "/api/e2ee/pc/group/contact", 16106, payload)
}

func (s *E2EEService) GroupUndo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainGroupE2EE, "/api/e2ee/pc/group/undoMsg", 16107, payload)
}

func (s *E2EEService) GroupMultiUndo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainGroupE2EE, "/api/e2ee/pc/group/multiUndoMsg", 16108, payload)
}

func (s *E2EEService) GroupDelete(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainGroupE2EE, "/api/e2ee/pc/group/deleteMsg", 16109, payload)
}

func (s *E2EEService) GroupDeleteConversation(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainGroupE2EE, "/api/e2ee/pc/group/deleteConv", 16110, payload)
}

func (s *E2EEService) GroupMention(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainGroupE2EE, "/api/e2ee/pc/group/mention", 16111, payload)
}

func (s *E2EEService) GroupForward(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainGroupE2EE, "/api/e2ee/pc/group/forward", 16112, payload)
}

func (s *E2EEService) GroupSendGIF(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainGroupE2EE, "/api/e2ee/pc/group/gif", 16113, payload)
}

func (s *E2EEService) GroupMarkDelivered(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainGroupE2EE, "/api/e2ee/pc/t/group/delivered", 16203, payload)
}

func (s *E2EEService) GroupMarkSeen(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.post(ctx, endpoints.DomainGroupE2EE, "/api/e2ee/pc/t/group/seen", 16204, payload)
}

func (s *E2EEService) post(ctx context.Context, domain, path string, cmd int, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, errors.New("zalo: e2ee service is unavailable")
	}
	if len(payload) == 0 {
		return nil, errors.New("zalo: prepared E2EE payload required")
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

func (s *E2EEService) signal(ctx context.Context, cmd uint16, payload map[string]any) (json.RawMessage, error) {
	if s == nil || s.client == nil {
		return nil, ErrSocketClosed
	}
	if len(payload) == 0 {
		return nil, errors.New("zalo: Signal payload required")
	}
	return s.client.requestSocket(ctx, cmd, map[string]any{"data": payload}, 10*time.Second)
}

// GetKey requests a prekey bundle via Signal command 541.
func (s *E2EEService) GetKey(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	req, err := bundleRequest(payload)
	if err != nil {
		return nil, err
	}
	return s.signal(ctx, 541, req)
}

func bundleRequest(payload map[string]any) (map[string]any, error) {
	req := map[string]any{"isReInit": 0, "msgInfoNoti": 0, "isAutoUpgrade": 0}
	maps.Copy(req, payload)
	if req["uids"] == nil {
		req["uids"] = []map[string]any{{"uid": req["uid"], "deviceId": req["deviceId"]}}
	}
	delete(req, "uid")
	delete(req, "deviceId")
	// Accept typed slices and values decoded from JSON without reducing UIDs
	// to floating-point numbers or modifying the caller's entries.
	raw, err := json.Marshal(req["uids"])
	if err != nil {
		return nil, err
	}
	var entries []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &entries); err != nil || len(entries) == 0 {
		return nil, errors.New("zalo: uid or non-empty uids required")
	}
	for _, entry := range entries {
		uid := entry["uid"]
		var uidText string
		if len(uid) > 0 && uid[0] == '"' {
			if err := json.Unmarshal(uid, &uidText); err != nil {
				return nil, err
			}
		} else if _, err := strconv.ParseUint(string(uid), 10, 64); err == nil {
			uidText = string(uid)
		}
		if strings.TrimSpace(uidText) == "" {
			return nil, errors.New("zalo: bundle request missing uid")
		}
		if device := entry["deviceId"]; len(device) == 0 || bytes.Equal(device, []byte("null")) {
			entry["deviceId"] = json.RawMessage("-1")
		} else if id, err := strconv.ParseInt(string(device), 10, 32); err != nil || id < -1 {
			return nil, errors.New("zalo: invalid bundle deviceId")
		}
	}
	req["uids"] = entries
	for _, key := range []string{"isReInit", "msgInfoNoti", "isAutoUpgrade"} {
		switch req[key] {
		case true:
			req[key] = 1
		case false, nil:
			req[key] = 0
		}
	}
	return req, nil
}

func (s *E2EEService) MGetKey(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.GetKey(ctx, payload)
}

func (s *E2EEService) SubmitKey(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.signal(ctx, 540, payload)
}

func (s *E2EEService) SubmitPreKeys(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.signal(ctx, 542, payload)
}

// GetKeyID defaults to the PC device. An unregistered device has null keyId and submitTs.
func (s *E2EEService) GetKeyID(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	req := map[string]any{"platformType": 2}
	maps.Copy(req, payload)
	if req["platformType"] == nil {
		req["platformType"] = 2
	}
	return s.signal(ctx, 564, req)
}

func (s *E2EEService) CheckCompatible(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.signal(ctx, 560, payload)
}

func (s *E2EEService) CheckGroupCompatible(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.signal(ctx, 562, payload)
}

func (s *E2EEService) SendWSSignal(ctx context.Context, cmd uint16, subCmd uint8, payload any) error {
	if s == nil || s.client == nil || s.client.Raw == nil {
		return errors.New("zalo: e2ee service is unavailable")
	}
	return s.client.Raw.SendWS(ctx, 1, cmd, subCmd, payload)
}
