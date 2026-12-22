package ws

import (
	"bytes"
	"compress/zlib"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/kami2k1/zalo-api/internal/crypto"
	"github.com/kami2k1/zalo-api/internal/httpclient"
)

func TestFrameEncodeDecodeUsesLittleEndianHeader(t *testing.T) {
	want := Frame{Version: 1, Cmd: 0x1234, SubCmd: 7, Body: []byte(`{"ok":true}`)}
	encoded := EncodeFrame(want)
	if encoded[0] != 1 || encoded[1] != 0x34 || encoded[2] != 0x12 || encoded[3] != 7 {
		t.Fatalf("unexpected header bytes: %v", encoded[:4])
	}
	got, err := DecodeFrame(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != want.Version || got.Cmd != want.Cmd || got.SubCmd != want.SubCmd || string(got.Body) != string(want.Body) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestDecodeFrameRejectsShortHeader(t *testing.T) {
	if _, err := DecodeFrame([]byte{1, 2, 3}); !errors.Is(err, ErrInvalidFrame) {
		t.Fatalf("got %v, want ErrInvalidFrame", err)
	}
}

func TestPlainReplyPreservesControlAndErrorFields(t *testing.T) {
	var got []byte
	conn := &Conn{config: Config{OnFrame: func(_ Frame, payload []byte) { got = payload }}}
	for _, body := range []string{
		`{"act":"typing","data":{"uid":"42"}}`,
		`{"act_type":"photo_success","fileId":42,"data":{"hdUrl":"image"}}`,
		`{"reqId":"abc","data":{"url":"image"}}`,
		`{"error_code":-8,"data":{"reqId":"abc"}}`,
		`{"error":-9,"data":{"reqId":"abc"}}`,
		`{"err":-10,"data":{"reqId":"abc"}}`,
	} {
		got = nil
		if err := conn.handleFrame(Frame{Version: 1, Cmd: 601, Body: []byte(body)}); err != nil {
			t.Fatal(err)
		}
		if string(got) != body {
			t.Errorf("got %s, want %s", got, body)
		}
	}
}

func TestEncodePingMatchesProtocol(t *testing.T) {
	const eventID int64 = 1700000000123
	data, err := EncodePing(eventID)
	if err != nil {
		t.Fatal(err)
	}
	frame, err := DecodeFrame(data)
	if err != nil {
		t.Fatal(err)
	}
	env, err := DecodeEnvelope(frame)
	if err != nil {
		t.Fatal(err)
	}
	if env.Cmd != 2 || env.SubCmd != 1 || env.Version != 1 {
		t.Fatalf("unexpected ping envelope: %+v", env)
	}
	var payload map[string]int64
	if err := json.Unmarshal(env.Data, &payload); err != nil {
		t.Fatal(err)
	}
	if payload["eventId"] != eventID {
		t.Fatalf("eventId=%d, want %d", payload["eventId"], eventID)
	}
}

func TestDecodePayloadEncryptModes(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	nonce := []byte("1234567890abcdef")
	aad := []byte("abcdef1234567890")
	plain := []byte(`{"error_code":0,"data":{"ok":true}}`)
	cipher := crypto.NewWSCipher()
	if err := cipher.SetKeyBase64(base64.StdEncoding.EncodeToString(key)); err != nil {
		t.Fatal(err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipherMode(block)
	if err != nil {
		t.Fatal(err)
	}
	sealed := gcm.Seal(nil, nonce, plain, aad)
	packet := append(append(append([]byte{}, nonce...), aad...), sealed...)
	got, err := DecodePayload(cipher, []byte(base64.StdEncoding.EncodeToString(packet)), EncryptTypeDecryptOnly)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(plain) {
		t.Fatalf("decrypt-only got %q", got)
	}

	var compressed bytes.Buffer
	zw := zlib.NewWriter(&compressed)
	if _, err := zw.Write(plain); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	got, err = DecodePayload(nil, []byte(base64.StdEncoding.EncodeToString(compressed.Bytes())), EncryptTypeInflateOnly)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(plain) {
		t.Fatalf("inflate-only got %q", got)
	}

	compressed.Reset()
	zw = zlib.NewWriter(&compressed)
	if _, err := zw.Write(plain); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	sealed = gcm.Seal(nil, nonce, compressed.Bytes(), aad)
	packet = append(append(append([]byte{}, nonce...), aad...), sealed...)
	got, err = DecodePayload(cipher, []byte(base64.StdEncoding.EncodeToString(packet)), EncryptTypeDecryptAndInflate)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(plain) {
		t.Fatalf("decrypt+inflate got %q", got)
	}
}

func TestParseAuthenServerFirstFrame(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	nonce := []byte("1234567890abcdef")
	aad := []byte("abcdef1234567890")
	plain := []byte(`{"error_code":0,"data":{"qCmds":[516,517],"ctrl_qCmds":[]}}`)
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipherMode(block)
	if err != nil {
		t.Fatal(err)
	}
	sealed := gcm.Seal(nil, nonce, plain, aad)
	packet := append(append(append([]byte{}, nonce...), aad...), sealed...)
	outer, err := json.Marshal(map[string]any{
		"error_code": 0,
		"key":        base64.StdEncoding.EncodeToString(key),
		"encrypt":    EncryptTypeDecryptOnly,
		"data":       base64.StdEncoding.EncodeToString(packet),
	})
	if err != nil {
		t.Fatal(err)
	}
	frame := Frame{Version: 1, Cmd: CmdAuthen, SubCmd: 0, Body: outer}
	cipher := crypto.NewWSCipher()
	_, got, err := ParseAuthen(frame, cipher)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(plain) || !cipher.HasKey() {
		t.Fatalf("got=%s hasKey=%v", got, cipher.HasKey())
	}
}

func TestSocketURLAndPollLanguage(t *testing.T) {
	now := time.UnixMilli(12345)
	got, err := SocketURL("wss://socket.example/ws?zpw_ver=694", now)
	if err != nil {
		t.Fatal(err)
	}
	if got != "wss://socket.example/ws?t=12345&zpw_ver=694" && got != "wss://socket.example/ws?zpw_ver=694&t=12345" {
		t.Fatalf("socket URL = %q", got)
	}
	poll, err := WithLanguage("https://auth.example/poll?token=x", "EN")
	if err != nil {
		t.Fatal(err)
	}
	if poll != "https://auth.example/poll?lang=en&token=x" && poll != "https://auth.example/poll?token=x&lang=en" {
		t.Fatalf("poll URL = %q", poll)
	}
}

func TestWebSocketListenerAuthPingAndReconnect(t *testing.T) {
	// Stop on the second authenticated ping. A busy CI host may take more
	// than a few ping intervals just to schedule its two TLS handshakes.
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	key := []byte("0123456789abcdef0123456789abcdef")
	keyB64 := base64.StdEncoding.EncodeToString(key)
	var connections int
	var mu sync.Mutex
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			t.Errorf("accept: %v", err)
			return
		}
		mu.Lock()
		connections++
		current := connections
		mu.Unlock()
		defer conn.Close(websocket.StatusNormalClosure, "")
		status := []byte(`{"error_code":0,"data":{"qCmds":[],"ctrl_qCmds":[]}}`)
		nonce := []byte("1234567890abcdef")
		aad := []byte("abcdef1234567890")
		block, _ := aes.NewCipher(key)
		gcm, _ := cipherMode(block)
		sealed := gcm.Seal(nil, nonce, status, aad)
		packet := append(append(append([]byte{}, nonce...), aad...), sealed...)
		outer, _ := json.Marshal(map[string]any{
			"error_code": 0,
			"key":        keyB64,
			"encrypt":    EncryptTypeDecryptOnly,
			"data":       base64.StdEncoding.EncodeToString(packet),
		})
		if err := conn.Write(r.Context(), websocket.MessageBinary, EncodeFrame(Frame{Version: 1, Cmd: CmdAuthen, Body: outer})); err != nil {
			t.Errorf("write AUTHEN: %v", err)
			return
		}
		_, pingData, err := conn.Read(r.Context())
		if err != nil {
			return
		}
		ping, err := DecodeFrame(pingData)
		if err != nil || ping.Cmd != CmdPing {
			t.Errorf("invalid ping frame: %+v err=%v", ping, err)
			return
		}
		if current == 1 {
			_ = conn.Close(websocket.StatusInternalError, "test reconnect")
			return
		}
		cancel()
		_ = conn.CloseNow()
	}))
	defer server.Close()
	jar, err := httpclient.NewSessionJar()
	if err != nil {
		t.Fatal(err)
	}
	cfg := Config{
		URL:            "wss" + strings.TrimPrefix(server.URL, "https") + "/ws",
		HTTPClient:     server.Client(),
		Jar:            jar,
		Cipher:         crypto.NewWSCipher(),
		PingInterval:   15 * time.Millisecond,
		AuthTimeout:    time.Second,
		ConnectTimeout: time.Second,
		ReconnectMin:   10 * time.Millisecond,
		ReconnectMax:   10 * time.Millisecond,
	}
	var connected int
	cfg.OnConnected = func(_ string, reconnected bool) {
		mu.Lock()
		defer mu.Unlock()
		if reconnected != (connected > 0) {
			t.Error("unexpected reconnect flag")
		}
		connected++
	}
	connection, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	err = connection.Run(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run error=%v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if connections < 2 || connected < 2 {
		t.Fatalf("connections=%d connected=%d", connections, connected)
	}
}

func TestWebSocketIdleTimeoutAndEndpointRotation(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	key := []byte("0123456789abcdef0123456789abcdef")
	keyB64 := base64.StdEncoding.EncodeToString(key)
	var mu sync.Mutex
	var paths []string
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return
		}
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()
		defer conn.Close(websocket.StatusNormalClosure, "")
		status := []byte(`{"error_code":0,"data":{"qCmds":[],"ctrl_qCmds":[]}}`)
		nonce := []byte("1234567890abcdef")
		aad := []byte("abcdef1234567890")
		block, _ := aes.NewCipher(key)
		gcm, _ := cipherMode(block)
		sealed := gcm.Seal(nil, nonce, status, aad)
		packet := append(append(append([]byte{}, nonce...), aad...), sealed...)
		outer, _ := json.Marshal(map[string]any{
			"error_code": 0,
			"key":        keyB64,
			"encrypt":    EncryptTypeDecryptOnly,
			"data":       base64.StdEncoding.EncodeToString(packet),
		})
		if err := conn.Write(r.Context(), websocket.MessageBinary, EncodeFrame(Frame{Version: 1, Cmd: CmdAuthen, Body: outer})); err != nil {
			return
		}
		// Read without replying so the client hits its idle timeout and
		// the handler exits when the upgraded connection closes.
		for {
			if _, _, err := conn.Read(ctx); err != nil {
				return
			}
		}
	}))
	defer server.Close()

	jar, err := httpclient.NewSessionJar()
	if err != nil {
		t.Fatal(err)
	}
	wsBase := "wss" + strings.TrimPrefix(server.URL, "https")
	cfg := Config{
		URLProvider: func(attempt int) string {
			if attempt == 0 {
				return wsBase + "/ws1"
			}
			return wsBase + "/ws2"
		},
		HTTPClient:      server.Client(),
		Jar:             jar,
		Cipher:          crypto.NewWSCipher(),
		PingInterval:    15 * time.Millisecond,
		ReadIdleTimeout: 35 * time.Millisecond,
		AuthTimeout:     time.Second,
		ConnectTimeout:  time.Second,
		ReconnectMin:    10 * time.Millisecond,
		ReconnectMax:    20 * time.Millisecond,
		OnConnected: func(endpoint string, reconnected bool) {
			if reconnected && strings.Contains(endpoint, "/ws2") {
				cancel()
			}
		},
	}
	connection, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := connection.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected a successful reconnect, got %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(paths) < 2 {
		t.Fatalf("expected idle timeout reconnect, got paths=%v", paths)
	}
	if paths[0] != "/ws1" || paths[1] != "/ws2" {
		t.Fatalf("expected endpoint rotation /ws1 -> /ws2, got %v", paths)
	}
}

func TestImmediateInitialPingAndPingActivePlainFrame(t *testing.T) {
	// 1. handleFrame routes CmdPingActive plain replies and CmdPing SubKeepActive,
	// while silently consuming standard CmdPing SubKeepAlive.
	var emitted []Frame
	var payloads [][]byte
	conn := &Conn{config: Config{OnFrame: func(f Frame, p []byte) {
		emitted = append(emitted, f)
		payloads = append(payloads, p)
	}}}
	if err := conn.handleFrame(Frame{Version: 1, Cmd: CmdPing, SubCmd: SubKeepAlive, Body: []byte(`{"error_code":0}`)}); err != nil {
		t.Fatal(err)
	}
	if len(emitted) != 0 {
		t.Fatalf("expected SubKeepAlive ping to be dropped, got %+v", emitted)
	}
	if err := conn.handleFrame(Frame{Version: 1, Cmd: CmdPing, SubCmd: SubKeepActive, Body: []byte(`{"error_code":0,"data":{"ok":true}}`)}); err != nil {
		t.Fatal(err)
	}
	if err := conn.handleFrame(Frame{Version: 1, Cmd: CmdPingActive, SubCmd: SubKeepAlive, Body: []byte(`{"error_code":0,"data":""}`)}); err != nil {
		t.Fatal(err)
	}
	if len(emitted) != 2 || emitted[0].Cmd != CmdPing || emitted[0].SubCmd != SubKeepActive || emitted[1].Cmd != CmdPingActive || string(payloads[1]) != `{"error_code":0,"data":""}` {
		t.Fatalf("unexpected emitted frames: %+v payloads=%q", emitted, payloads)
	}

	// 2. Immediate initial WS ping fires right after AUTHEN even with long PingInterval.
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	key := []byte("0123456789abcdef0123456789abcdef")
	keyB64 := base64.StdEncoding.EncodeToString(key)
	pingSeen := make(chan Frame, 1)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wsConn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			t.Errorf("accept: %v", err)
			return
		}
		defer wsConn.Close(websocket.StatusNormalClosure, "")
		status := []byte(`{"error_code":0,"data":{"qCmds":[],"ctrl_qCmds":[]}}`)
		nonce := []byte("1234567890abcdef")
		aad := []byte("abcdef1234567890")
		block, _ := aes.NewCipher(key)
		gcm, _ := cipherMode(block)
		sealed := gcm.Seal(nil, nonce, status, aad)
		packet := append(append(append([]byte{}, nonce...), aad...), sealed...)
		outer, _ := json.Marshal(map[string]any{
			"error_code": 0,
			"key":        keyB64,
			"encrypt":    EncryptTypeDecryptOnly,
			"data":       base64.StdEncoding.EncodeToString(packet),
		})
		if err := wsConn.Write(r.Context(), websocket.MessageBinary, EncodeFrame(Frame{Version: 1, Cmd: CmdAuthen, Body: outer})); err != nil {
			return
		}
		_, raw, err := wsConn.Read(r.Context())
		if err != nil {
			return
		}
		if f, err := DecodeFrame(raw); err == nil {
			pingSeen <- f
		}
		cancel()
	}))
	defer server.Close()

	jar, err := httpclient.NewSessionJar()
	if err != nil {
		t.Fatal(err)
	}
	c, err := New(Config{
		URL:            "wss" + strings.TrimPrefix(server.URL, "https") + "/ws",
		HTTPClient:     server.Client(),
		Jar:            jar,
		Cipher:         crypto.NewWSCipher(),
		PingInterval:   30 * time.Second, // Must NOT wait 30s for first ping!
		AuthTimeout:    time.Second,
		ConnectTimeout: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = c.Run(ctx)
	select {
	case f := <-pingSeen:
		if f.Cmd != CmdPing || f.SubCmd != SubKeepAlive {
			t.Fatalf("unexpected initial ping frame: %+v", f)
		}
	default:
		t.Fatal("expected immediate initial WS ping right after AUTHEN")
	}
}

func cipherMode(block cipher.Block) (cipher.AEAD, error) {
	return cipher.NewGCMWithNonceSize(block, 16)
}

func waitFor(t *testing.T, fn func() bool) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if fn() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("condition did not become true")
}
