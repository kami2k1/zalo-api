package client

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/kami2k1/zalo-api/internal/crypto"
)

// The PC response handler checks both the HTTP status and an explicit
// error_code before allowing any local cleanup or subsequent group writes.
func TestGroupDecisionPCRejectsMissingOrInvalidStatus(t *testing.T) {
	for _, op := range []struct {
		name string
		call func(*Client) error
	}{
		{"leave", func(c *Client) error { return c.Group.Leave(t.Context(), "g11", false) }},
		{"disperse", func(c *Client) error { return c.Group.Disperse(t.Context(), "g11") }},
		{"owner", func(c *Client) error { return c.Group.ChangeOwner(t.Context(), "g11", "200") }},
		{"upgrade", func(c *Client) error { _, err := c.Group.UpgradeCommunity(t.Context(), "g11"); return err }},
		{"quota", func(c *Client) error { _, err := c.Group.GetCommunityQuota(t.Context(), "g11"); return err }},
		{"successor", func(c *Client) error {
			_, err := c.Group.CheckQuotaCommunityMember(t.Context(), "g11", "200")
			return err
		}},
	} {
		t.Run(op.name, func(t *testing.T) {
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				_, _ = io.WriteString(w, `{"data":{"canUpgr":true}}`)
			}))
			defer srv.Close()
			c := newServiceTestClient(t, srv.URL)
			defer c.Close()
			if err := op.call(c); err == nil || calls.Load() != 1 {
				t.Fatalf("missing group status: calls=%d err=%v", calls.Load(), err)
			}
		})
	}
}

func TestGroupDecisionPCLeaveRequiresConfirmedReply(t *testing.T) {
	sessionReply := func(inner string) string {
		t.Helper()
		payload, err := crypto.EncryptSessionString(inner, serviceTestSessionKey)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprintf(`{"error_code":0,"data":%q}`, payload)
	}
	const denied = `{"error_code":167,"error_message":"denied","data":{"content":"denied"}}`
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		ok      bool
		apiCode int
	}{
		{"forbidden", 403, `{"message":"denied"}`, false, 0},
		{"non-200 with zero", 403, `{"error_code":0,"data":{}}`, false, 0},
		{"timeout message", 408, `{"error_message":"timeout"}`, false, 0},
		{"gateway failure", 503, `{}`, false, 0},
		{"empty object", 200, `{}`, false, 0},
		{"null object", 200, `null`, false, 0},
		{"null status", 200, `{"error_code":null}`, false, 0},
		{"invalid status", 200, `{"error_code":"ok"}`, false, 0},
		{"nested null status", 200, `{"error_code":0,"data":{"error_code":null}}`, false, 0},
		{"outer denial", 200, denied, false, 167},
		{"nested denial", 200, `{"error_code":0,"data":` + denied + `}`, false, 167},
		{"session denial", 200, sessionReply(denied), false, 167},
		{"session missing status", 200, sessionReply(`{"message":"busy"}`), false, 0},
		{"session null status", 200, sessionReply(`{"error_code":null}`), false, 0},
		{"accepted no data", 200, `{"error_code":0}`, true, 0},
		{"accepted decimal string", 200, `{"error_code":"0","data":null}`, true, 0},
		{"accepted decoded status", 200, `{"error_code":0,"data":{"error_code":"0","data":{"revision":8}}}`, true, 0},
		{"accepted business object", 200, `{"error_code":0,"data":{"data":{"revision":8}}}`, true, 0},
		{"accepted session", 200, sessionReply(`{"error_code":0,"data":{"revision":8}}`), true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			c := newServiceTestClient(t, srv.URL)
			defer c.Close()
			err := c.Group.Leave(t.Context(), "g11", false)
			if (err == nil) != tc.ok || calls.Load() != 1 {
				t.Fatalf("leave: calls=%d err=%v want success=%t", calls.Load(), err, tc.ok)
			}
			var status interface{ HTTPStatus() int }
			if tc.status != 200 && (!errors.As(err, &status) || status.HTTPStatus() != tc.status) {
				t.Fatalf("lost HTTP %d: %v", tc.status, err)
			}
			var api *APIError
			if tc.apiCode != 0 && (!errors.As(err, &api) || api.ServiceCode != 11189 || api.ErrorCode != tc.apiCode || api.Message != "denied" || string(api.Data) != `{"content":"denied"}`) {
				t.Fatalf("lost denial details: %v", err)
			}
		})
	}
}
