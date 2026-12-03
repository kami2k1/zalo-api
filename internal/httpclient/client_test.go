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
