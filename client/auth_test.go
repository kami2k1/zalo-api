package client

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kami2k1/zalo-api/internal/crypto"
	"github.com/kami2k1/zalo-api/internal/httpclient"
	"github.com/kami2k1/zalo-api/model"
)

func TestNewClientPersistsAndRestoresSession(t *testing.T) {
	sessionPath := filepath.Join(t.TempDir(), "nested", "session.json")
	client, err := NewClient(Config{SessionFile: sessionPath})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.jar.SetAppCookie("secret"); err != nil {
		t.Fatal(err)
	}
	decryptKey := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef"))
	if err := client.http.SetDecryptKey(decryptKey); err != nil {
		t.Fatal(err)
	}
	client.session.SelfID = model.ID("1234567890123456789")
	client.session.DecryptKey = decryptKey
	if err := client.persistSession(); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(sessionPath)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("session permissions = %o, want 600", info.Mode().Perm())
	}

	restored, err := NewClient(Config{SessionFile: sessionPath})
	if err != nil {
		t.Fatal(err)
	}
	if !restored.isAuthenticated() {
		t.Fatal("restored session is not authenticated")
	}
	if restored.SelfID() != client.SelfID() {
		t.Fatalf("restored self ID %q, want %q", restored.SelfID(), client.SelfID())
	}
}

func TestLoginQRRunsWithHTTPFixtures(t *testing.T) {
	var requestedQR bool
	var scanAttempts int
	var server *httptest.Server
	server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/login/getServerInfo":
			_, _ = w.Write([]byte(`{"error_code":0,"data":{"zpw_ver":694,"zpw_type":24,"zpw_ws":["wss://socket.example/ws"],"zpw_service_map_v3":{"chat":["https://chat.example"]}}}`))
		case "/api/login/reqqr":
			requestedQR = true
			if r.URL.Query().Get("zcid") == "" || r.URL.Query().Get("params") == "" {
				t.Errorf("expected encrypted QR request params")
			}
			writeEncryptedPreAuthJSON(t, w, r, map[string]any{
				"qr_cnt":         "qr-content",
				"chk_wait_scan":  server.URL + "/scan",
				"chk_wait_cfirm": server.URL + "/confirm",
				"qr_retry":       2,
				"qr_timeout":     2,
			})
		case "/scan":
			scanAttempts++
			_, _ = w.Write([]byte(`{"error_code":0,"data":{"uid":"1234567890123456789"}}`))
		case "/confirm":
			_, _ = w.Write([]byte(`{"error_code":0,"data":{"uid":"1234567890123456789","dkey":"1234567890123456789","zpw_sek":"session-cookie"}}`))
		case "/api/login/getLoginInfo":
			payload, err := decryptPreAuthRequest(r)
			if err != nil {
				t.Errorf("decrypt login info request: %v", err)
				return
			}
			for _, key := range []string{"imei", "computer_name", "language", "ts"} {
				if payload[key] == nil {
					t.Errorf("login info request missing %q: %#v", key, payload)
				}
			}
			writeEncryptedPreAuthJSON(t, w, r, map[string]any{
				"dkey":     "1234567890123456789",
				"zpw_enk":  "MDEyMzQ1Njc4OWFiY2RlZg==",
				"config":   map[string]any{"zpw_ws": []string{"wss://socket.example/ws"}},
				"settings": map[string]any{},
			})
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewClient(Config{
		SessionFile: filepath.Join(t.TempDir(), "session.json"),
		AuthDomain:  server.URL,
		HTTPClient:  server.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	var states []QRState
	err = client.Auth.LoginQR(context.Background(), LoginQROptions{OnState: func(state QRState) { states = append(states, state) }})
	if err != nil {
		t.Fatal(err)
	}
	if !requestedQR || scanAttempts != 1 {
		t.Fatalf("requestedQR=%v scanAttempts=%d", requestedQR, scanAttempts)
	}
	if client.SelfID() != model.ID("1234567890123456789") {
		t.Fatalf("self ID = %q", client.SelfID())
	}
	if !client.isAuthenticated() {
		t.Fatal("client is not authenticated after fixture login")
	}
	want := []QRState{QRStateRequesting, QRStateWaitingScan, QRStateWaitingConfirm, QRStateAuthenticated}
	if len(states) != len(want) {
		t.Fatalf("states = %#v", states)
	}
	for i := range want {
		if states[i] != want[i] {
			t.Fatalf("states = %#v, want %#v", states, want)
		}
	}
}

func TestLoginQRMultiLayerRenewUpdatesConfirmURL(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/login/getServerInfo":
			_, _ = w.Write([]byte(`{"error_code":0,"data":{"zpw_ver":694,"zpw_type":24,"zpw_ws":["wss://socket.example/ws"],"zpw_service_map_v3":{"chat":["https://chat.example"]}}}`))
		case "/api/login/reqqr":
			writeEncryptedPreAuthJSON(t, w, r, map[string]any{
				"qr_cnt":         "qr-content-1",
				"chk_wait_scan":  server.URL + "/scan1",
				"chk_wait_cfirm": server.URL + "/confirm1",
				"qr_retry":       1,
				"qr_timeout":     2,
			})
		case "/scan1":
			renewBody, _ := json.Marshal(map[string]any{
				"error_code":    CodeScanRenewQR,
				"error_message": "renew qr",
				"data": map[string]any{
					"qr_cnt":         "qr-content-2",
					"chk_wait_scan":  server.URL + "/scan2",
					"chk_wait_cfirm": server.URL + "/confirm2",
					"qr_retry":       1,
					"qr_timeout":     2,
				},
			})
			_, _ = w.Write(renewBody)
		case "/scan2":
			_, _ = w.Write([]byte(`{"error_code":0,"data":{"avatar":"https://avatar.example/a.jpg","display_name":"Test"}}`))
		case "/confirm1":
			_, _ = w.Write([]byte(`{"error_code":18012,"error_message":"Invalid status"}`))
		case "/confirm2":
			_, _ = w.Write([]byte(`{"error_code":0,"data":{"uid":"1234567890123456789","dkey":"1234567890123456789","zpw_sek":"session-cookie"}}`))
		case "/api/login/getLoginInfo":
			writeEncryptedPreAuthJSON(t, w, r, map[string]any{
				"dkey":     "1234567890123456789",
				"zpw_enk":  "MDEyMzQ1Njc4OWFiY2RlZg==",
				"config":   map[string]any{"zpw_ws": []string{"wss://socket.example/ws"}},
				"settings": map[string]any{},
			})
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewClient(Config{
		SessionFile: filepath.Join(t.TempDir(), "session.json"),
		AuthDomain:  server.URL,
		HTTPClient:  server.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	var states []QRState
	var images [][]byte
	err = client.Auth.LoginQR(context.Background(), LoginQROptions{
		OnState:   func(state QRState) { states = append(states, state) },
		OnQRImage: func(b []byte) { images = append(images, b) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(images) != 2 || bytes.Equal(images[0], images[1]) {
		t.Fatal("QR renewal did not supply a fresh image")
	}
	for _, data := range images {
		if _, err := png.Decode(bytes.NewReader(data)); err != nil {
			t.Fatal(err)
		}
	}
	want := []QRState{QRStateRequesting, QRStateWaitingScan, QRStateWaitingScan, QRStateWaitingConfirm, QRStateAuthenticated}
	if len(states) != len(want) {
		t.Fatalf("states = %#v, want %#v", states, want)
	}
	for i := range want {
		if states[i] != want[i] {
			t.Fatalf("states = %#v, want %#v", states, want)
		}
	}
}

func TestQRCallbackWithoutFiles(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	client, err := NewClient(Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	var image []byte
	opts := LoginQROptions{OnQRImage: func(data []byte) { image = data }}
	if err := client.Auth.presentQR(qrLoginData{QRCount: "fixture"}, opts); err != nil {
		t.Fatal(err)
	}
	if len(image) == 0 {
		t.Fatal("missing image")
	}
	encoded := "data:image/png;base64," + base64.StdEncoding.EncodeToString(image)
	image = nil
	if err := client.Auth.presentQR(qrLoginData{Base64QR: encoded}, opts); err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(image)); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 0 {
		t.Fatalf("unexpected QR files, count=%d err=%v", len(files), err)
	}
}

func TestRefreshSessionRenewsDecryptKeyAndHealsSessionFile(t *testing.T) {
	oldKey := base64.StdEncoding.EncodeToString([]byte("oldkey0123456789"))
	newKey := base64.StdEncoding.EncodeToString([]byte("newkey0123456789"))
	longExpiry := time.Date(2094, 12, 15, 8, 16, 16, 0, time.UTC)

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/login/getServerInfo":
			_, _ = w.Write([]byte(`{"error_code":0,"data":{"zpw_ver":694,"zpw_type":24,"zpw_ws":["wss://ws-info.example/ws"]}}`))
		case "/api/login/getLoginInfo":
			writeEncryptedPreAuthJSON(t, w, r, map[string]any{
				"uid":        "1234567890123456789",
				"send2me_id": "999888777",
				"zpw_enk":    newKey,
				"config": map[string]any{
					"zpw_ws": []string{"wss://ws-refreshed.example/ws"},
				},
			})
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	sessionPath := filepath.Join(t.TempDir(), "session.json")
	if err := writeSessionSnapshot(sessionPath, SessionSnapshot{
		SelfID:     model.ID("1234567890123456789"),
		DecryptKey: oldKey,
		Cookies: []httpclient.StoredCookie{
			{Name: "zpw_sek", Value: "tok-2094", Domain: ".zaloapp.com", Path: "/", URL: "https://zaloapp.com", Expires: time.Now().Add(-24 * time.Hour), Secure: true, HttpOnly: true},
			{Name: "zpw_sek", Value: "tok-2094", Domain: "zalo.me", Path: "/", URL: "https://qr.id.zalo.me", Expires: longExpiry, Secure: true, HttpOnly: true},
		},
	}); err != nil {
		t.Fatalf("writeSessionSnapshot: %v", err)
	}

	client, err := NewClient(Config{
		SessionFile: sessionPath,
		AuthDomain:  server.URL,
		HTTPClient:  server.Client(),
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })

	if err := client.Auth.RefreshSession(context.Background()); err != nil {
		t.Fatalf("RefreshSession: %v", err)
	}

	snap := client.Session()
	if snap.DecryptKey != newKey {
		t.Fatalf("DecryptKey = %q, want %q", snap.DecryptKey, newKey)
	}
	if snap.Send2MeID != model.ID("999888777") {
		t.Fatalf("Send2MeID = %q, want 999888777", snap.Send2MeID)
	}
	if len(snap.WSEndpoints) == 0 || snap.WSEndpoints[0] != "wss://ws-refreshed.example/ws" {
		t.Fatalf("unexpected WSEndpoints: %v", snap.WSEndpoints)
	}
	healedAppCookie := false
	for _, c := range snap.Cookies {
		if c.Name == "zpw_sek" && c.Domain == ".zaloapp.com" && c.Expires.After(time.Now().Add(365*24*time.Hour)) {
			healedAppCookie = true
		}
	}
	if !healedAppCookie {
		t.Fatalf("expected .zaloapp.com cookie healed with long expiry, got %#v", snap.Cookies)
	}

	reloaded, err := NewClient(Config{SessionFile: sessionPath})
	if err != nil {
		t.Fatalf("reload NewClient: %v", err)
	}
	t.Cleanup(func() { _ = reloaded.Close() })
	if reloaded.Session().DecryptKey != newKey {
		t.Fatalf("persisted DecryptKey = %q, want %q", reloaded.Session().DecryptKey, newKey)
	}
	if reloaded.jar.ZPWSek() != "tok-2094" {
		t.Fatalf("persisted zpw_sek = %q, want tok-2094", reloaded.jar.ZPWSek())
	}
}

func TestRefreshSessionTemporaryFailures(t *testing.T) {
	for _, tc := range []struct {
		name string
		path string
		want error
	}{
		{"cancelled", "", context.Canceled},
		{"server config unavailable", "/api/login/getServerInfo", nil},
		{"login info unavailable", "/api/login/getLoginInfo", nil},
		{"rate limited", "/api/login/getLoginInfo", ErrRateLimited},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == tc.path {
					if tc.want == ErrRateLimited {
						_, _ = w.Write([]byte(`{"error_code":18012}`))
					} else {
						http.Error(w, "temporary failure", http.StatusServiceUnavailable)
					}
					return
				}
				if tc.path == "/api/login/getLoginInfo" && r.URL.Path == "/api/login/getServerInfo" {
					_, _ = w.Write([]byte(`{"error_code":0,"data":{}}`))
					return
				}
				t.Errorf("unexpected request %s", r.URL.Path)
				http.NotFound(w, r)
			}))
			defer server.Close()
			c := newServiceTestClient(t, server.URL)
			defer c.Close()
			listener, stop := context.WithCancel(t.Context())
			defer stop()
			c.socketCancel = stop
			c.config.OnSessionChange = func(SessionSnapshot) { t.Error("persisted a failed refresh") }
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if tc.want == context.Canceled {
				cancel()
			}
			err := c.Auth.LoginQR(ctx, LoginQROptions{OnState: func(s QRState) { t.Errorf("unexpected QR state %s", s) }})
			if tc.want != nil {
				if !errors.Is(err, tc.want) {
					t.Fatalf("got %v, want %v", err, tc.want)
				}
			} else {
				var status *httpclient.HTTPError
				if !errors.As(err, &status) || status.StatusCode != http.StatusServiceUnavailable || status.Path != tc.path {
					t.Fatalf("expected HTTP 503 from %s, got %v", tc.path, err)
				}
			}
			if !c.isAuthenticated() || c.jar.ZPWSek() != "fixture-session" || c.http.DecryptKey() != serviceTestSessionKey || listener.Err() != nil {
				t.Fatal("temporary failure invalidated the active session")
			}
		})
	}
}

func TestLoginSessionValidatesBeforeReplacingDeviceState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.json")
	client, err := NewClient(Config{SessionFile: path, DeviceName: "test-device", Language: "vi"})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	initial := client.Session()
	snapshot := SessionSnapshot{
		SelfID:     "123",
		DecryptKey: serviceTestSessionKey,
		Cookies:    []httpclient.StoredCookie{{Name: "zpw_sek", Value: "original", Domain: ".zaloapp.com", Path: "/"}},
	}
	if err := client.Auth.LoginSession(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	invalid := snapshot
	invalid.Version = sessionSnapshotVersion + 1
	if err := client.Auth.LoginSession(t.Context(), invalid); !errors.Is(err, ErrUnsupportedSessionVersion) {
		t.Fatalf("unexpected version error %v", err)
	}
	invalid = snapshot
	invalid.Cookies = []httpclient.StoredCookie{{Name: "zpw_sek", Value: "stale", Domain: ".zaloapp.com", Path: "/", Expires: time.Now().Add(-time.Hour)}}
	if err := client.Auth.LoginSession(t.Context(), invalid); !errors.Is(err, ErrNotAuthenticated) {
		t.Fatalf("unexpected expired-cookie error %v", err)
	}
	restored, err := NewClient(Config{SessionFile: path})
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	for _, c := range []*Client{client, restored} {
		session := c.Session()
		if !c.isAuthenticated() || c.jar.ZPWSek() != "original" || c.SelfID() != snapshot.SelfID {
			t.Fatal("bad import replaced the previous login")
		}
		if session.IMEI != initial.IMEI || session.ComputerName != initial.ComputerName || session.Language != initial.Language || session.FirstLaunchTime != initial.FirstLaunchTime {
			t.Fatal("partial import lost original device identity")
		}
	}
}

func TestPollHandlesRenewExpiredAndURLValidation(t *testing.T) {
	cases := []struct {
		name       string
		status     int
		body       string
		attempts   int
		allowRenew bool
		wantCode   int
	}{
		{name: "success", body: `{"error_code":0,"data":{"ok":true}}`},
		{name: "renew scan QR", body: `{"error_code":-20,"data":{"qr_cnt":"new"}}`, allowRenew: true, wantCode: CodeScanRenewQR},
		{name: "rate limit retry then fail", body: `{"error_code":18012,"error_message":"rate limited"}`, attempts: 2, wantCode: CodeRateLimitExceeded},
		{name: "expired json", body: `{"error_code":408,"error_message":"expired"}`, attempts: 2, wantCode: CodeQRExpired},
		{name: "expired http 408 empty", status: http.StatusRequestTimeout, body: ``, attempts: 3, wantCode: CodeQRExpired},
		{name: "expired http 408 json", status: http.StatusRequestTimeout, body: `{"error_code":408,"error_message":"timeout"}`, attempts: 2, wantCode: CodeQRExpired},
		{name: "rejected", body: `{"error_code":18010,"error_message":"rejected"}`, wantCode: CodeQRUserRejected},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var hits int
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits++
				if tc.status != 0 {
					w.WriteHeader(tc.status)
				}
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			client, err := NewClient(Config{AuthDomain: server.URL, HTTPClient: server.Client()})
			if err != nil {
				t.Fatal(err)
			}
			attempts := tc.attempts
			if attempts == 0 {
				attempts = 1
			}
			got, err := client.Auth.poll(context.Background(), server.URL+"/poll", attempts, time.Second, tc.allowRenew)
			if tc.wantCode == 0 {
				if err != nil || string(got) != `{"ok":true}` {
					t.Fatalf("got=%s err=%v", got, err)
				}
				return
			}
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.ErrorCode != tc.wantCode {
				t.Fatalf("error=%v, want API code %d", err, tc.wantCode)
			}
			if tc.wantCode == CodeQRExpired {
				if !errors.Is(err, ErrQRExpired) {
					t.Fatalf("expected errors.Is(err, ErrQRExpired) for %v", err)
				}
				if hits != attempts {
					t.Fatalf("hits=%d, want %d", hits, attempts)
				}
			}
		})
	}
}

func TestValidatePollURLRejectsExternalAndUserInfo(t *testing.T) {
	client, err := NewClient(Config{AuthDomain: "https://auth.example"})
	if err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{
		"https://attacker.example/poll",
		"https://user:pass@auth.example/poll",
		"http://auth.example/poll",
		"https://auth.example/poll#fragment",
	} {
		if err := client.Auth.validatePollURL(raw); err == nil {
			t.Errorf("expected %q to be rejected", raw)
		}
	}
}

func TestValidatePollURLAllowsZaloServiceHosts(t *testing.T) {
	client, err := NewClient(Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })
	for _, raw := range []string{
		"https://wpa.chat.zalo.me/poll",
		"https://id.zalo.me/poll",
		"https://wpa.zaloapp.com/poll",
	} {
		if err := client.Auth.validatePollURL(raw); err != nil {
			t.Errorf("expected trusted host for %q: %v", raw, err)
		}
	}
	for _, raw := range []string{
		"https://zalo.me.attacker.example/poll",
		"https://fakezalo.me/poll",
		"https://id.zalo.me:8443/poll",
		"http://id.zalo.me/poll",
		"https://user:pass@id.zalo.me/poll",
	} {
		if err := client.Auth.validatePollURL(raw); err == nil {
			t.Errorf("expected %q to be rejected", raw)
		}
	}
}

func writeEncryptedPreAuthJSON(t *testing.T, w http.ResponseWriter, r *http.Request, value any) {
	t.Helper()
	key, err := preAuthEncryptKey(r)
	if err != nil {
		t.Errorf("derive pre-auth key: %v", err)
		return
	}
	payload, err := json.Marshal(value)
	if err != nil {
		t.Errorf("marshal response: %v", err)
		return
	}
	encrypted, err := crypto.AESCBCEncryptZeroIV([]byte(key), payload)
	if err != nil {
		t.Errorf("encrypt response: %v", err)
		return
	}
	encoded := base64.StdEncoding.EncodeToString(encrypted)
	_, _ = w.Write([]byte(`{"error_code":0,"data":` + mustJSON(encoded) + `}`))
}

func decryptPreAuthRequest(r *http.Request) (map[string]any, error) {
	key, err := preAuthEncryptKey(r)
	if err != nil {
		return nil, err
	}
	plain, err := crypto.DecodeParamResponse(key, r.URL.Query().Get("params"))
	if err != nil {
		return nil, err
	}
	var payload map[string]any
	if err := json.Unmarshal(plain, &payload); err != nil {
		return nil, err
	}
	return payload, nil
}

func preAuthEncryptKey(r *http.Request) (string, error) {
	query := r.URL.Query()
	zcid := query.Get("zcid")
	zcidExt := query.Get("zcid_ext")
	if zcid == "" || zcidExt == "" || query.Get("params") == "" {
		return "", errors.New("encrypted parameter query is incomplete")
	}
	return crypto.DeriveEncryptKey(strings.ToUpper(crypto.MD5Hex(zcidExt)), zcid), nil
}

func mustJSON(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return string(data)
}

func TestGetLoginInfoPopulatesUINFromDKey(t *testing.T) {
	// Live Zalo PC getLoginInfo returns `dkey` (and omits top-level `UIN`);
	// Real Zalo PC maps `UIN: e.data.data.dkey` (compact-app-pc.pretty.js:19623306).
	key := base64.StdEncoding.EncodeToString([]byte("dkey0123456789ab"))
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/login/getServerInfo":
			_, _ = w.Write([]byte(`{"error_code":0,"data":{"zpw_ver":694,"zpw_type":24}}`))
		case "/api/login/getLoginInfo":
			writeEncryptedPreAuthJSON(t, w, r, map[string]any{
				"uid":        "85577000111222333",
				"dkey":       "407430987",
				"send2me_id": "999888777",
				"zpw_enk":    key,
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	sessionPath := filepath.Join(t.TempDir(), "session.json")
	if err := writeSessionSnapshot(sessionPath, SessionSnapshot{
		SelfID:     model.ID("85577000111222333"),
		DecryptKey: key,
		Cookies: []httpclient.StoredCookie{
			{Name: "zpw_sek", Value: "tok-dkey", Domain: ".zaloapp.com", Path: "/", URL: "https://zaloapp.com", Expires: time.Now().Add(24 * time.Hour), Secure: true, HttpOnly: true},
		},
	}); err != nil {
		t.Fatalf("writeSessionSnapshot: %v", err)
	}

	c, err := NewClient(Config{SessionFile: sessionPath, AuthDomain: server.URL, HTTPClient: server.Client()})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	defer c.Close()

	if err := c.Auth.RefreshSession(t.Context()); err != nil {
		t.Fatalf("RefreshSession: %v", err)
	}
	if got := c.UIN(); got != model.ID("407430987") {
		t.Fatalf("c.UIN() = %q, want %q (from getLoginInfo.dkey)", got, "407430987")
	}

	reloaded, err := NewClient(Config{SessionFile: sessionPath})
	if err != nil {
		t.Fatalf("reload NewClient: %v", err)
	}
	defer reloaded.Close()
	if got := reloaded.UIN(); got != model.ID("407430987") {
		t.Fatalf("reloaded c.UIN() = %q, want %q", got, "407430987")
	}
}
