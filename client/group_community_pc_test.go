package client

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestCommunityQuotaAndUpgradePCRequests(t *testing.T) {
	for _, tc := range []struct {
		path    string
		command int
	}{
		{"/api/group/quota/community", 12181},
		{"/api/group/upgrade/community", 12180},
	} {
		t.Run(tc.path, func(t *testing.T) {
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				params, err := encryptedPayloadFromRequest(r)
				if r.Method != http.MethodGet || r.URL.Path != tc.path || err != nil || len(params) != 2 || params["grId"] != "9007199254740997" || params["language"] != "en" {
					t.Errorf("request differs from PC: %s %s %v (%v)", r.Method, r.URL.Path, params, err)
				}
				_, _ = io.WriteString(w, `{"error_code":166,"error_message":"fixture: requires owner"}`)
			}))
			defer srv.Close()
			client := newServiceTestClient(t, srv.URL)
			issue := client.Group.GetCommunityQuota
			if tc.command == 12180 {
				issue = client.Group.UpgradeCommunity
			}
			data, err := issue(t.Context(), "g9007199254740997")
			var apiErr *APIError
			if calls.Load() != 1 || len(data) != 0 || !errors.As(err, &apiErr) || apiErr.ServiceCode != tc.command || apiErr.ErrorCode != 166 {
				t.Fatalf("calls=%d data=%s err=%v", calls.Load(), data, err)
			}
		})
	}
}
