package zalo

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kami2k1/zalo-api/internal/crypto"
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
			_, _ = w.Write([]byte(`{"error_code":0,"data":{"zpw_ver":694,"zpw_type":30,"zpw_ws":["wss://socket.example/ws"],"zpw_service_map_v3":{"chat":["https://chat.example"]}}}`))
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
			_, _ = w.Write([]byte(`{"error_code":0,"data":{"zpw_ver":694,"zpw_type":30,"zpw_ws":["wss://socket.example/ws"],"zpw_service_map_v3":{"chat":["https://chat.example"]}}}`))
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
	var states []QRState
	err = client.Auth.LoginQR(context.Background(), LoginQROptions{OnState: func(state QRState) { states = append(states, state) }})
	if err != nil {
		t.Fatal(err)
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
