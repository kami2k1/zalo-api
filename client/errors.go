package client

import (
	"encoding/json"
	"errors"
	"fmt"
)

var (
	ErrUnsupportedOperation  = errors.New("zalo: unsupported operation")
	ErrUploadPending         = errors.New("zalo: media upload is not ready")
	ErrNotAuthenticated      = errors.New("zalo: client is not authenticated")
	ErrMissingDecryptKey     = errors.New("zalo: session decrypt key (zpw_enk) unavailable")
	ErrQRExpired             = errors.New("zalo: qr code expired")
	ErrQRRejected            = errors.New("zalo: login rejected on mobile device")
	ErrQRRelinkFailed        = errors.New("zalo: device relink failed")
	ErrSessionExpired        = errors.New("zalo: session expired")
	ErrCloudSessionRejected  = errors.New("zalo: cloud message service rejected session")
	ErrGroupChatLocked       = errors.New("zalo: group chat is locked for members")
	ErrBlockedByUser         = errors.New("zalo: blocked by target user")
	ErrStrangerLinkForbidden = errors.New("zalo: sending links to strangers is restricted")
	ErrRateLimited           = errors.New("zalo: rate limited by server")
	ErrInvalidEncryption     = errors.New("zalo: invalid encryption protocol")
	ErrSocketClosed          = errors.New("zalo: websocket is closed")
	ErrUnsupportedHandler    = errors.New("zalo: unsupported handler function signature")
)

const (
	CodeOK                  = 0
	CodeScanRenewQR         = -20
	CodeRelinkFail          = -21
	CodeRetryLater          = 112
	CodeBlockedByUser       = 119
	CodeStrangerLink        = 243
	CodeQRExpired           = 408
	CodeSessionExpired      = 600
	CodeSessionInvalid      = 604
	CodeGroupLocked         = 804
	CodeMaxConnections      = 3000
	CodeQRUserRejected      = 18010
	CodeRateLimitExceeded   = 18012
	CodeDecryptFailed       = 18060
	CodeInvalidEncryptProto = 19000

	// Group invite-link join error codes (GET /api/group/link/join, cmd 11825;
	// compact-app-pc.pretty.js:168609-168698 & lang-vi).
	GroupJoinCodeBlockedByOwner     = 166
	GroupJoinCodeGroupFull          = 172
	GroupJoinCodeMaxGroups          = 177
	GroupJoinCodeAlreadyMember      = 178
	GroupJoinCodeLinkNotFound       = 227
	GroupJoinCodeLinkExpired        = 228
	GroupJoinCodeWaitingApproval    = 240
	GroupJoinCodeNoPermission       = 257
	GroupJoinCodeNoModifyPermission = 259
	GroupJoinCodeBlockShareLimit    = 833
)

type APIError struct {
	ServiceCode int
	ErrorCode   int
	Message     string
	Data        json.RawMessage
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("zalo api error (service=%d, code=%d): %s", e.ServiceCode, e.ErrorCode, e.Message)
	}
	return fmt.Sprintf("zalo api error (service=%d, code=%d)", e.ServiceCode, e.ErrorCode)
}

func isCloudHistoryService(serviceCode int) bool {
	switch serviceCode {
	case 12503, 12504, 12506, 12507, 12508, 12509:
		return true
	default:
		return false
	}
}

// IsCloudHistory reports whether this APIError originated from a /api/cm/*
// Cloud Message history endpoint.
func (e *APIError) IsCloudHistory() bool {
	return e != nil && isCloudHistoryService(e.ServiceCode)
}

// GroupJoinErrorCode extracts the Zalo API error code if err wraps an *APIError.
func GroupJoinErrorCode(err error) (int, bool) {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return 0, false
	}
	return apiErr.ErrorCode, true
}

// IsGroupJoinWaitingApproval reports whether JoinByLink returned server code
// 240 (WAITING_FOR_APPROVE — join request sent to group admins for approval).
func IsGroupJoinWaitingApproval(err error) bool {
	code, ok := GroupJoinErrorCode(err)
	return ok && code == GroupJoinCodeWaitingApproval
}

// IsGroupJoinAlreadyMember reports whether JoinByLink returned server code
// 178 (ALREADY_IN_THE_GROUP).
func IsGroupJoinAlreadyMember(err error) bool {
	code, ok := GroupJoinErrorCode(err)
	return ok && code == GroupJoinCodeAlreadyMember
}

func (e *APIError) Unwrap() error {
	switch e.ErrorCode {
	case CodeQRExpired:
		return ErrQRExpired
	case CodeQRUserRejected:
		return ErrQRRejected
	case CodeRelinkFail:
		return ErrQRRelinkFailed
	case CodeSessionInvalid:
		if isCloudHistoryService(e.ServiceCode) {
			return ErrCloudSessionRejected
		}
		return ErrSessionExpired
	case CodeSessionExpired, CodeMaxConnections:
		return ErrSessionExpired
	case CodeGroupLocked:
		return ErrGroupChatLocked
	case CodeBlockedByUser:
		return ErrBlockedByUser
	case CodeStrangerLink:
		return ErrStrangerLinkForbidden
	case CodeDecryptFailed, CodeInvalidEncryptProto:
		return ErrInvalidEncryption
	case CodeRetryLater, CodeRateLimitExceeded:
		return ErrRateLimited
	default:
		if e.ServiceCode == 11134 && e.ErrorCode != 0 {
			return ErrSessionExpired
		}
		return nil
	}
}
