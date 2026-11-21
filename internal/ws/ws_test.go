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
		<-r.Context().Done()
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
	cfg.OnConnected = func(_ string, _ bool) { mu.Lock(); connected++; mu.Unlock() }
	connection, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()
	err = connection.Run(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Run error=%v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if connections < 2 || connected < 2 {
		t.Fatalf("connections=%d connected=%d", connections, connected)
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
