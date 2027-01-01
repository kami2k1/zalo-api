package client

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"

	"github.com/kami2k1/zalo-api/internal/httpclient"
)

func TestDesktopProtocolUsesCurrentBuildWhenRestoringSettings(t *testing.T) {
	for osName, want := range map[string]int{"linux": 25, "windows": 24, "darwin": 23} {
		if got := desktopClientType(osName); got != want {
			t.Fatalf("%s type=%d", osName, got)
		}
	}
	platform := desktopClientType(runtime.GOOS)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/api/login/getServerInfo" || q.Get("client_version") != "700" || q.Get("type") != strconv.Itoa(platform) || r.UserAgent() != httpclient.BuildUserAgent(platform, 700) {
			t.Errorf("inconsistent desktop version in server-info")
		}
		fmt.Fprint(w, `{"error_code":0,"data":{"setttings":{"features":{"zocr":{"is_enabled":true}}}}}`)
	}))
	defer server.Close()
	stale := SessionSnapshot{Version: 1, SelfID: "5401", IMEI: "desktop-fixture", ZPWVersion: 694, ZPWType: 30, LoginType: 24, DecryptKey: serviceTestSessionKey,
		Cookies: []httpclient.StoredCookie{{Name: "zpw_sek", Value: "fixture", Domain: ".zalo.me", Path: "/"}}}
	path := filepath.Join(t.TempDir(), "session.json")
	if err := writeSessionSnapshot(path, stale); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []string{"fresh", "file", "import"} {
		t.Run(tc, func(t *testing.T) {
			cfg := Config{DesktopVersion: 700, AuthDomain: server.URL, HTTPClient: server.Client()}
			if tc == "file" {
				cfg.SessionFile = path
			}
			c, err := NewClient(cfg)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			if tc == "import" {
				if err = c.Auth.LoginSession(t.Context(), stale); err != nil {
					t.Fatal(err)
				}
			}
			s := c.Session()
			if s.ZPWVersion != 700 || s.ZPWType != platform || s.LoginType != platform {
				t.Fatal("obsolete desktop metadata")
			}
			if tc != "fresh" && (s.IMEI != stale.IMEI || s.SelfID != stale.SelfID) {
				t.Fatal("client identity changed")
			}
			if _, err := c.Auth.GetServerInfo(t.Context()); err != nil {
				t.Fatal(err)
			}
			if !c.PhotoOCRConfig().Enabled {
				t.Fatal("missing feature in server-info")
			}
		})
	}
	after, err := os.ReadFile(path)
	if err != nil || string(before) != string(after) {
		t.Fatal("read-only setup rewrote saved session")
	}
	// Independent callers retain explicit non-PC versions and types.
	stale.ZPWVersion, stale.LoginType = 812, 30
	generic, err := NewClient(Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer generic.Close()
	if err = generic.Auth.LoginSession(t.Context(), stale); err != nil {
		t.Fatal(err)
	}
	if s := generic.Session(); s.ZPWVersion != 812 || s.ZPWType != 30 || s.LoginType != 30 {
		t.Fatal("desktop policy applied to unconfigured caller")
	}
}
