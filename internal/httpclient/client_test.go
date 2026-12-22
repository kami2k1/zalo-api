package httpclient

import (
	"compress/gzip"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	fhttp "github.com/bogdanfinn/fhttp"
	tls_client "github.com/bogdanfinn/tls-client"
	"github.com/bogdanfinn/tls-client/profiles"
)

func hasGREASE(values []uint16) bool {
	for _, v := range values {
		// RFC 8701 GREASE values have identical nibbles of the form 0x?A?A.
		if (v&0x0f0f) == 0x0a0a && (v>>8) == (v&0xff) {
			return true
		}
	}
	return false
}

func captureClientHello(t *testing.T, dialFn func(addr string)) tls.ClientHelloInfo {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	var (
		wg       sync.WaitGroup
		hello    tls.ClientHelloInfo
		gotHello bool
		stopErr  = errors.New("captured client hello")
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		rawConn, acceptErr := ln.Accept()
		if acceptErr != nil {
			return
		}
		defer rawConn.Close()
		tlsConn := tls.Server(rawConn, &tls.Config{
			GetConfigForClient: func(info *tls.ClientHelloInfo) (*tls.Config, error) {
				hello = *info
				hello.CipherSuites = slices.Clone(info.CipherSuites)
				hello.SupportedProtos = slices.Clone(info.SupportedProtos)
				hello.SupportedVersions = slices.Clone(info.SupportedVersions)
				gotHello = true
				return nil, stopErr
			},
		})
		_ = tlsConn.Handshake()
	}()

	dialFn(ln.Addr().String())
	wg.Wait()
	if !gotHello {
		t.Fatal("did not capture ClientHello")
	}
	return hello
}

func TestChrome108FingerprintsForHTTPAndWS(t *testing.T) {
	c, err := New(Options{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer c.Close()

	if c.tlsHC == nil {
		t.Fatal("expected tlsHC to be initialized by default")
	}

	httpHello := captureClientHello(t, func(addr string) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_, _ = c.GetRawURL(ctx, "https://"+addr+"/ping", 2*time.Second)
	})
	if !hasGREASE(httpHello.CipherSuites) {
		t.Fatalf("expected Chrome GREASE cipher suite in HTTP ClientHello, got %x", httpHello.CipherSuites)
	}
	if !slices.Contains(httpHello.SupportedProtos, "h2") || !slices.Contains(httpHello.SupportedProtos, "http/1.1") {
		t.Fatalf("expected HTTP ALPN [h2 http/1.1], got %v", httpHello.SupportedProtos)
	}

	tr, ok := c.HTTPClient().Transport.(*http.Transport)
	if !ok || tr.DialTLSContext == nil {
		t.Fatalf("expected WebSocket http.Transport with DialTLSContext, got %#v", c.HTTPClient().Transport)
	}
	wsHello := captureClientHello(t, func(addr string) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		conn, dialErr := tr.DialTLSContext(ctx, "tcp", addr)
		if dialErr == nil && conn != nil {
			_ = conn.Close()
		}
	})
	if !hasGREASE(wsHello.CipherSuites) {
		t.Fatalf("expected Chrome GREASE cipher suite in WS ClientHello, got %x", wsHello.CipherSuites)
	}
	if !slices.Equal(wsHello.SupportedProtos, []string{"http/1.1"}) {
		t.Fatalf("expected WS ALPN [http/1.1], got %v", wsHello.SupportedProtos)
	}
}

func TestTLSClientHTTP2AndDecompression(t *testing.T) {
	var seenProto string
	var seenUA string
	var seenCookie string
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenProto = r.Proto
		seenUA = r.Header.Get("User-Agent")
		seenCookie = r.Header.Get("Cookie")
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Content-Type", "application/json")
		gz := gzip.NewWriter(w)
		_, _ = gz.Write([]byte(`{"error_code":0,"data":{"ok":true}}`))
		_ = gz.Close()
	}))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()

	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())

	jar, err := NewSessionJar()
	if err != nil {
		t.Fatalf("NewSessionJar: %v", err)
	}
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("parse srv URL: %v", err)
	}
	jar.AsFHTTP().SetCookies(u, []*fhttp.Cookie{{Name: "zpw_sek", Value: "secret-123"}})
	if got := jar.ZPWSek(); got != "secret-123" {
		t.Fatalf("expected zpw_sek synced from fhttp jar, got %q", got)
	}

	tlsHC, err := tls_client.NewHttpClient(
		tls_client.NewNoopLogger(),
		tls_client.WithClientProfile(profiles.Chrome_108),
		tls_client.WithCookieJar(jar.AsFHTTP()),
		tls_client.WithTimeoutMilliseconds(0),
		tls_client.WithTransportOptions(&tls_client.TransportOptions{RootCAs: pool}),
	)
	if err != nil {
		t.Fatalf("NewHttpClient: %v", err)
	}
	defer tlsHC.Close()

	c := &Client{
		tlsHC:          tlsHC,
		defaultTimeout: 5 * time.Second,
		jar:            jar,
		userAgent:      "ZaloPC-win32-24v694",
	}
	env, err := c.GetRawURL(context.Background(), srv.URL+"/api/test", 5*time.Second)
	if err != nil {
		t.Fatalf("GetRawURL: %v", err)
	}
	if env.ErrorCode != 0 {
		t.Fatalf("unexpected error_code: %d", env.ErrorCode)
	}
	if seenProto != "HTTP/2.0" {
		t.Fatalf("expected HTTP/2.0 over Chrome_108 ALPN, got %q", seenProto)
	}
	if seenUA != "ZaloPC-win32-24v694" {
		t.Fatalf("expected ZaloPC User-Agent, got %q", seenUA)
	}
	if seenCookie != "zpw_sek=secret-123" {
		t.Fatalf("expected Cookie header zpw_sek=secret-123, got %q", seenCookie)
	}
}

func TestSessionJarImportHealsExpiredCopiesAndPreservesLongTTL(t *testing.T) {
	jar, err := NewSessionJar()
	if err != nil {
		t.Fatalf("NewSessionJar: %v", err)
	}
	expired := time.Now().Add(-48 * time.Hour)
	longFuture := time.Date(2094, 12, 15, 8, 16, 16, 0, time.UTC)

	err = jar.Import([]StoredCookie{
		{Name: "zpw_sek", Value: "real-token", Domain: ".zaloapp.com", Path: "/", URL: "https://zaloapp.com", Expires: expired, Secure: true, HttpOnly: true},
		{Name: "zpw_sek", Value: "real-token", Domain: ".zalo.me", Path: "/", URL: "https://zalo.me", Expires: expired, Secure: true, HttpOnly: true},
		{Name: "zpw_sek", Value: "real-token", Domain: "chat.zalo.me", Path: "/", URL: "https://chat.zalo.me", Expires: expired, Secure: true, HttpOnly: true},
		{Name: "zpw_sek", Value: "real-token", Domain: ".chat.zalo.me", Path: "/", URL: "https://wpa.chat.zalo.me", Expires: expired, Secure: true, HttpOnly: true},
		{Name: "zpw_sek", Value: "real-token", Domain: "zalo.me", Path: "/", URL: "https://qr.id.zalo.me", Expires: longFuture, Secure: true, HttpOnly: true},
	})
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if got := jar.ZPWSek(); got != "real-token" {
		t.Fatalf("ZPWSek() = %q, want real-token", got)
	}
	if exp := jar.ZPWSekExpiry(); exp.Before(longFuture.Add(-time.Second)) {
		t.Fatalf("ZPWSekExpiry() = %v, want ~%v", exp, longFuture)
	}
	if hdr := jar.CookieHeaderFor("https://zaloapp.com/test"); !strings.Contains(hdr, "zpw_sek=real-token") {
		t.Fatalf("expected healed zaloapp.com cookie header, got %q", hdr)
	}
	if hdr := jar.CookieHeaderFor("https://wpa.chat.zalo.me/test"); !strings.Contains(hdr, "zpw_sek=real-token") {
		t.Fatalf("expected healed wpa.chat.zalo.me cookie header, got %q", hdr)
	}

	// Rotating zpw_sek via Set-Cookie updates active cookie and SyncAppCookies propagates it.
	qrURL, _ := url.Parse("https://qr.id.zalo.me")
	jar.SetCookies(qrURL, []*http.Cookie{{
		Name: "zpw_sek", Value: "rotated-token", Domain: "zalo.me", Path: "/", Expires: longFuture,
	}})
	if got := jar.ZPWSek(); got != "rotated-token" {
		t.Fatalf("after rotation ZPWSek() = %q, want rotated-token", got)
	}
	if err := jar.SyncAppCookies(); err != nil {
		t.Fatalf("SyncAppCookies: %v", err)
	}
	if hdr := jar.CookieHeaderFor("https://zaloapp.com/test"); !strings.Contains(hdr, "zpw_sek=rotated-token") {
		t.Fatalf("expected rotated zaloapp.com cookie header, got %q", hdr)
	}

	// Default TTL on SetAppCookie when no server expiry exists must exceed 7 days (>= 300d).
	freshJar, err := NewSessionJar()
	if err != nil {
		t.Fatalf("NewSessionJar fresh: %v", err)
	}
	if err := freshJar.SetAppCookie("fresh-token"); err != nil {
		t.Fatalf("SetAppCookie: %v", err)
	}
	if exp := freshJar.ZPWSekExpiry(); !exp.After(time.Now().Add(300 * 24 * time.Hour)) {
		t.Fatalf("expected long default TTL (>300d), got %v", exp)
	}
}

func TestNonTransient4xxDoesNotRetry(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("<html><body>404 Not Found</body></html>"))
	}))
	defer srv.Close()

	c, err := New(Options{HTTPClient: srv.Client(), MaxRetries: 2})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer c.Close()

	start := time.Now()
	_, err = c.executeWithRetryCommand(context.Background(), "group", http.MethodGet, srv.URL+"/api/group/history", "", nil, requestOptions{commandID: 11170})
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("expected HTTP 404 error")
	}
	if hits != 1 {
		t.Fatalf("expected 1 attempt for HTTP 404 (no retry), got %d (elapsed=%v)", hits, elapsed)
	}
	var statusErr interface{ HTTPStatus() int }
	if !errors.As(err, &statusErr) || statusErr.HTTPStatus() != http.StatusNotFound {
		t.Fatalf("expected HTTPStatus() == 404, got err=%v", err)
	}

	// Verify 5xx still retries as expected.
	var hits500 int
	srv500 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits500++
		if hits500 == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte(`{"error_code":0,"data":{"ok":true}}`))
	}))
	defer srv500.Close()

	c2, err := New(Options{HTTPClient: srv500.Client(), MaxRetries: 1})
	if err != nil {
		t.Fatalf("New 500: %v", err)
	}
	defer c2.Close()

	env, err := c2.executeWithRetryCommand(context.Background(), "group", http.MethodGet, srv500.URL+"/api/test", "", nil, requestOptions{commandID: 11170})
	if err != nil || env == nil || env.ErrorCode != 0 {
		t.Fatalf("expected 502 to retry and succeed, got env=%+v err=%v", env, err)
	}
	if hits500 != 2 {
		t.Fatalf("expected 2 attempts for 502->200, got %d", hits500)
	}
}
