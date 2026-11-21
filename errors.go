package zalo

import (
	"encoding/json"
	"errors"
	"fmt"
)

var (
	ErrNotAuthenticated      = errors.New("zalo: client is not authenticated")
	ErrMissingDecryptKey     = errors.New("zalo: session decrypt key (zpw_enk) unavailable")
	ErrQRExpired             = errors.New("zalo: qr code expired")
	ErrQRRejected            = errors.New("zalo: login rejected on mobile device")
	ErrQRRelinkFailed        = errors.New("zalo: device relink failed")
	ErrSessionExpired        = errors.New("zalo: session expired")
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
	CodeGroupLocked         = 804
	CodeQRUserRejected      = 18010
	CodeRateLimitExceeded   = 18012
	CodeDecryptFailed       = 18060
	CodeInvalidEncryptProto = 19000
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

func (e *APIError) Unwrap() error {
	switch e.ErrorCode {
	case CodeQRExpired:
		return ErrQRExpired
	case CodeQRUserRejected:
		return ErrQRRejected
	case CodeRelinkFail:
		return ErrQRRelinkFailed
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
		return nil
	}
}
