package client

import (
	"context"
	"encoding/json"
	"fmt"
)

// Deprecated: Use SendRingRing.
func (s *CallService) SendSignal(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.SendRingRing(ctx, payload)
}

// Deprecated: Use AnswerAck.
func (s *CallService) SendChange(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.AnswerAck(ctx, payload)
}

// Deprecated: Use Answer.
func (s *CallService) SendReply(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.Answer(ctx, payload)
}

// Deprecated: No matching PC operation. Use an explicit signaling method.
func (s *CallService) SendOSRequest(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("Call.SendOSRequest: %w", ErrUnsupportedOperation)
}

// Deprecated: No matching PC operation. Use an explicit signaling method.
func (s *CallService) SendCheck(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("Call.SendCheck: %w", ErrUnsupportedOperation)
}

// Deprecated: No matching PC operation. Use an explicit signaling method.
func (s *CallService) SendCallback(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("Call.SendCallback: %w", ErrUnsupportedOperation)
}

// Deprecated: No matching PC operation. Use an explicit signaling method.
func (s *CallService) SendFeedback(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("Call.SendFeedback: %w", ErrUnsupportedOperation)
}

// Deprecated: Use LogEndCall.
func (s *CallService) SendUpdateChange(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.LogEndCall(ctx, payload)
}

// Deprecated: No matching PC operation. Use an explicit signaling method.
func (s *CallService) SendNotif(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("Call.SendNotif: %w", ErrUnsupportedOperation)
}

// Deprecated: No matching PC operation. Use an explicit signaling method.
func (s *CallService) SendSubSignal(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("Call.SendSubSignal: %w", ErrUnsupportedOperation)
}

// Deprecated: No matching PC operation. Use an explicit signaling method.
func (s *CallService) GroupCallFeedback(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("Call.GroupCallFeedback: %w", ErrUnsupportedOperation)
}

// Deprecated: No matching PC operation. Use an explicit signaling method.
func (s *CallService) GroupCallGetAll(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("Call.GroupCallGetAll: %w", ErrUnsupportedOperation)
}

// Deprecated: Use GroupCallBroadcast.
func (s *CallService) GroupCallHostCmd(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return s.GroupCallBroadcast(ctx, payload)
}

// Deprecated: No matching PC operation. Use an explicit signaling method.
func (s *CallService) GroupCallJoinByLink(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("Call.GroupCallJoinByLink: %w", ErrUnsupportedOperation)
}

// Deprecated: No matching PC operation. Use an explicit signaling method.
func (s *CallService) GroupCallInfoByLink(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("Call.GroupCallInfoByLink: %w", ErrUnsupportedOperation)
}

// Deprecated: No matching PC operation. Use an explicit signaling method.
func (s *CallService) GroupCallVerifyByLink(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("Call.GroupCallVerifyByLink: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) RequestMessage(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.RequestMessage: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) UpgradeStatus(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.UpgradeStatus: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) SendMessageV2(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.SendMessageV2: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) MGetPreKeyIDs(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.MGetPreKeyIDs: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) UpdateChainInfo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.UpdateChainInfo: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) UpdateKeyStore(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.UpdateKeyStore: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) DeleteChatFlow(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.DeleteChatFlow: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) VerifySession(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.VerifySession: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) AckVerifySession(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.AckVerifySession: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) GetMediaRecent(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.GetMediaRecent: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) UpdateMediaInfo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.UpdateMediaInfo: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) GroupSendMessageV2(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.GroupSendMessageV2: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) GroupUpdateConfig(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.GroupUpdateConfig: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) GroupGetConfig(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.GroupGetConfig: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) GroupCheckMember(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.GroupCheckMember: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) GroupGetSenderKey(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.GroupGetSenderKey: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) GroupSubmitSenderKey(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.GroupSubmitSenderKey: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) GroupRequestSenderKey(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.GroupRequestSenderKey: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) GroupUpdateChainInfo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.GroupUpdateChainInfo: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) GroupDeleteFlow(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.GroupDeleteFlow: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) GroupInvite(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.GroupInvite: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) GroupJoinLink(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.GroupJoinLink: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) GroupJoinInvBox(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.GroupJoinInvBox: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) GroupApprovePending(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.GroupApprovePending: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) GroupGetMediaRecent(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.GroupGetMediaRecent: %w", ErrUnsupportedOperation)
}

// Deprecated: This name had no matching PC endpoint. Use a supported REST or Signal operation.
func (s *E2EEService) GroupUpdateMediaInfo(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
	return nil, fmt.Errorf("E2EE.GroupUpdateMediaInfo: %w", ErrUnsupportedOperation)
}
