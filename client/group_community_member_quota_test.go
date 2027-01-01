package client

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestCheckQuotaCommunityMemberPC(t *testing.T) {
	for _, tc := range []struct {
		name, reply          string
		can, others, invalid bool
		code                 int
	}{
		{name: "eligible", reply: `{"error_code":0,"data":{"canUpgr":true}}`, can: true},
		{name: "different member", reply: `{"error_code":0,"data":{"canUpgr":0,"othersCanUpgr":1,"content":{"vi":"Chọn người khác"}}}`, others: true},
		{name: "no candidate", reply: `{"error_code":0,"data":{"data":{"canUpgr":"0","othersCanUpgr":false}}}`},
		{name: "exceeded", reply: `{"error_code":186,"data":{"content":{"vi":"Đã đạt giới hạn"}}}`, code: 186},
		{name: "missing qualification", reply: `{"error_code":0,"data":{"othersCanUpgr":true}}`, invalid: true},
		{name: "invalid qualification", reply: `{"error_code":0,"data":{"canUpgr":-1}}`, invalid: true},
		{name: "empty data", reply: `{"error_code":0,"data":null}`, invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Method != http.MethodGet || r.URL.Path != "/api/group/quota/members-comm" {
					t.Errorf("wrong method or route: %s %s", r.Method, r.URL.Path)
				}
				p, err := encryptedPayloadFromRequest(r)
				if err != nil || len(p) != 3 || p["uid"] != "9007199254740997" || p["grId"] != "1234" || p["language"] != "en" {
					t.Errorf("incorrect member quota payload: %v (%v)", p, err)
				}
				_, _ = io.WriteString(w, tc.reply)
			}))
			defer server.Close()
			c := newServiceTestClient(t, server.URL)
			result, err := c.Group.CheckQuotaCommunityMember(t.Context(), "g1234", "9007199254740997")
			if calls.Load() != 1 {
				t.Fatalf("request count=%d", calls.Load())
			}
			if tc.code != 0 {
				var apiErr *APIError
				if result != nil || !errors.As(err, &apiErr) || apiErr.ErrorCode != tc.code || apiErr.ServiceCode != 12182 || len(apiErr.Data) == 0 {
					t.Fatalf("lost quota denial: result=%+v err=%v", result, err)
				}
				return
			}
			if tc.invalid {
				if result != nil || err == nil {
					t.Fatal("accepted an ambiguous quota response")
				}
				return
			}
			if err != nil || result == nil || result.CanUpgrade != tc.can || result.OthersCanUpgrade != tc.others {
				t.Fatalf("result=%+v err=%v", result, err)
			}
			if tc.others && string(result.Content) != `{"vi":"Chọn người khác"}` {
				t.Fatal("lost localized denial")
			}
		})
	}
}

func TestCheckQuotaCommunityMemberRequiresBothIDs(t *testing.T) {
	c := newServiceTestClient(t, "http://127.0.0.1:1")
	if _, err := c.Group.CheckQuotaCommunityMember(t.Context(), "g", "123"); err == nil {
		t.Fatal("empty group ID")
	}
	if _, err := c.Group.CheckQuotaCommunityMember(t.Context(), "g123", ""); err == nil {
		t.Fatal("empty successor ID")
	}
}
