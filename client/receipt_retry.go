package client

import (
	"slices"
	"time"
)

// SeenRetryConfig is the account's retry_send_seen configuration. The desktop
// defaults to 72 hours when the server supplies no timeout. An explicit zero
// disables resubmission, but does not prevent an initial acknowledgement.
type SeenRetryConfig struct {
	TimeoutMS int   `json:"timeout_ms"`
	NotRetry  []int `json:"not_retry,omitempty"`
}

const defaultSeenRetryWindow = 72 * time.Hour

func (p ReceiptConfig) clone() ReceiptConfig {
	if p.SeenRetry != nil {
		policy := *p.SeenRetry
		policy.NotRetry = slices.Clone(policy.NotRetry)
		p.SeenRetry = &policy
	}
	return p
}

func (p ReceiptConfig) SeenRetryWindow() time.Duration {
	if p.SeenRetry == nil {
		return defaultSeenRetryWindow
	}
	if p.SeenRetry.TimeoutMS < 0 || p.SeenRetry.TimeoutMS > 1<<31-1 {
		return 0
	}
	return time.Duration(p.SeenRetry.TimeoutMS) * time.Millisecond
}

// CanRetrySeenCode excludes both terminal errors handled before the PC retry
// queue and any additional exclusions supplied for this account.
func (p ReceiptConfig) CanRetrySeenCode(code int) bool {
	return p.SeenRetryWindow() > 0 && code != 114 && code != -69 &&
		(p.SeenRetry == nil || !slices.Contains(p.SeenRetry.NotRetry, code))
}

func (p *ReceiptConfig) ingestSeenRetry(raw map[string]any) {
	next := p.clone().SeenRetry
	if next == nil {
		next = &SeenRetryConfig{TimeoutMS: int(defaultSeenRetryWindow.Milliseconds())}
	}
	changed := false
	if ms, ok := serverConfigInt(raw["timeout"], 0, 1<<31-1); ok {
		next.TimeoutMS, changed = ms, true
	}
	// Only replace the list when the entire value is valid. Malformed
	// settings should not silently re-enable a terminal server response.
	if values, ok := raw["not_retry"].([]any); ok && len(values) <= 256 {
		codes := make([]int, 0, len(values))
		valid := true
		for _, v := range values {
			code, ok := serverConfigInt(v, -1<<31, 1<<31-1)
			if !ok {
				valid = false
				break
			}
			if !slices.Contains(codes, code) {
				codes = append(codes, code)
			}
		}
		if valid {
			next.NotRetry, changed = codes, true
		}
	}
	if changed {
		p.SeenRetry = next
	}
}
