package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/kami2k1/zalo-api/internal/endpoints"
	"github.com/kami2k1/zalo-api/model"
)

func TestMobileIDMappingPCRequest(t *testing.T) {
	if got := endpoints.NewRegistry().Resolve(endpoints.DomainMobileID); got != "https://zwid.api.zalo.me" {
		t.Errorf("missing dedicated V1 mobile identity service")
	}
	for _, tc := range []struct {
		name              string
		users, groups     []model.ID
		want, response    string
		userIDs, groupIDs []model.ID
		failure           bool
	}{
		{"both", []model.ID{"22", "11"}, []model.ID{"12", "23"}, `{"fids":[22,11],"gids":[12,23]}`, `{"error_code":0,"data":{"fids":["9007199254740993",449],"gids":["g122",123]}}`, []model.ID{"9007199254740993", "449"}, []model.ID{"122", "123"}, false},
		{"users", []model.ID{"22"}, nil, `{"fids":[22]}`, `{"error_code":0,"data":{"fids":["333"]}}`, []model.ID{"333"}, nil, false},
		{"groups", nil, []model.ID{"11", "12", "13"}, `{"gids":[11,12,13]}`, `{"error_code":0,"data":{"gids":[null,"0","g222"]}}`, nil, []model.ID{"", "", "222"}, false},
		{"empty", nil, nil, "", "", nil, nil, false},
		{"bad user", []model.ID{"u22"}, nil, "", "", nil, nil, true},
		{"bad group", nil, []model.ID{"g22"}, "", "", nil, nil, true},
		{"leading zero", nil, []model.ID{"022"}, "", "", nil, nil, true},
		{"zero", nil, []model.ID{"0"}, "", "", nil, nil, true},
		{"fraction", []model.ID{"1.2"}, nil, "", "", nil, nil, true},
		{"short", []model.ID{"11", "12"}, []model.ID{"23"}, `{"fids":[11,12],"gids":[23]}`, `{"error_code":0,"data":{"fids":["555"],"gids":["123"]}}`, nil, nil, true},
		{"extra group", []model.ID{"11"}, nil, `{"fids":[11]}`, `{"error_code":0,"data":{"fids":["555"],"gids":["123"]}}`, nil, nil, true},
		{"invalid literal", nil, []model.ID{"23"}, `{"gids":[23]}`, `{"error_code":0,"data":{"gids":[{"id":"123"}]}}`, nil, nil, true},
		{"wrong namespace", []model.ID{"11"}, nil, `{"fids":[11]}`, `{"error_code":0,"data":{"fids":["g333"]}}`, nil, nil, true},
		{"service failure", []model.ID{"11"}, nil, `{"fids":[11]}`, `{"error_code":-42}`, nil, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Method != http.MethodPost || r.URL.Path != "/api/znoise" || len(r.URL.Query()) != 2 || r.URL.Query().Get("zpw_ver") == "" || r.URL.Query().Get("zpw_type") == "" {
					t.Error("unexpected mobile ID request")
				}
				if err := r.ParseForm(); err != nil || len(r.PostForm) != 1 || len(r.PostForm["params"]) != 1 {
					t.Error("expected one encrypted params form field")
				}
				v, err := encryptedPayloadFromRequest(r)
				if err != nil {
					t.Error("invalid request payload")
				} else {
					data, err := json.Marshal(v)
					if err != nil {
						t.Error("cannot serialize fixture")
						return
					}
					checkWireJSON(t, data, tc.want)
				}
				fmt.Fprint(w, tc.response)
			}))
			defer server.Close()
			c := newServiceTestClient(t, server.URL)
			defer c.Close()
			c.registry.RestoreServiceMap(nil, map[string]string{endpoints.DomainMobileID: server.URL})
			u, g, err := c.Profile.ResolveMobileIDs(t.Context(), tc.users, tc.groups)
			if (err != nil) != tc.failure || !slices.Equal(u, tc.userIDs) || !slices.Equal(g, tc.groupIDs) {
				t.Fatalf("unexpected result: %v %v %v", u, g, err)
			}
			if tc.name == "service failure" {
				var api *APIError
				if !errors.As(err, &api) || api.ServiceCode != 12390 || api.ErrorCode != -42 {
					t.Fatalf("wrong service error %v", err)
				}
			}
			if (tc.want == "" && calls.Load() != 0) || (tc.want != "" && calls.Load() != 1) {
				t.Fatalf("unexpected requests=%d", calls.Load())
			}
		})
	}
}
