package crypto_test

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"

	"github.com/kami2k1/zalo-api/internal/crypto"
)

func TestComputeSignKey(t *testing.T) {
	got := crypto.ComputeSignKey("getserverinfo", map[string]string{
		"b": "2",
		"a": "1",
	})
	want := crypto.MD5Hex("zsecuregetserverinfo12")
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestParamCipherRoundTrip(t *testing.T) {
	pc, err := crypto.NewParamCipher(24, "test-imei-123", 1700000000000, "abcdef12")
	if err != nil {
		t.Fatal(err)
	}
	wantSeed := fmt.Sprintf("24,%s,%d", "test-imei-123", int64(1700000000000))
	wantZCIDBytes, err := crypto.AESCBCEncryptZeroIV([]byte(crypto.ParamCipherKey), []byte(wantSeed))
	if err != nil {
		t.Fatal(err)
	}
	if pc.ZCID != strings.ToUpper(hex.EncodeToString(wantZCIDBytes)) {
		t.Fatalf("zcid = %s, does not match seed %q", pc.ZCID, wantSeed)
	}
	if len(pc.EncryptKey) != 32 {
		t.Fatalf("expected 32-byte key, got %d", len(pc.EncryptKey))
	}
	encoded, err := pc.EncodePayload(map[string]any{
		"imei":     "test-imei-123",
		"language": "vi",
	})
	if err != nil {
		t.Fatal(err)
	}
	escaped := crypto.EncodeURIComponent(encoded)
	plain, err := crypto.DecodeParamResponse(pc.EncryptKey, escaped)
	if err != nil {
		t.Fatal(err)
	}
	if string(plain) != `{"imei":"test-imei-123","language":"vi"}` {
		t.Fatalf("unexpected decrypted json: %s", string(plain))
	}
}

func TestSessionCipherRoundTrip(t *testing.T) {
	rawKey := []byte("0123456789abcdef0123456789abcdef")
	zpwEnk := base64.StdEncoding.EncodeToString(rawKey)
	ct, err := crypto.EncryptSessionJSON(map[string]any{"message": "xin chào", "toid": "123"}, zpwEnk)
	if err != nil {
		t.Fatal(err)
	}
	out, err := crypto.DecryptSessionString(crypto.EncodeURIComponent(ct), zpwEnk)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != `{"message":"xin chào","toid":"123"}` {
		t.Fatalf("unexpected session plaintext: %s", string(out))
	}
}

func TestWSCipher16ByteNonce(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	iv := []byte("1234567890abcdef")
	aad := []byte("abcdef1234567890")
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCMWithNonceSize(block, 16)
	if err != nil {
		t.Fatal(err)
	}
	sealed := gcm.Seal(nil, iv, []byte(`{"msgs":[]}`), aad)
	packet := append(append(append([]byte{}, iv...), aad...), sealed...)

	wsCipher := crypto.NewWSCipher()
	if err := wsCipher.SetKeyBase64(base64.StdEncoding.EncodeToString(key)); err != nil {
		t.Fatal(err)
	}
	opened, err := wsCipher.DecryptBase64(base64.StdEncoding.EncodeToString(packet))
	if err != nil {
		t.Fatal(err)
	}
	if string(opened) != `{"msgs":[]}` {
		t.Fatalf("unexpected ws plaintext: %s", string(opened))
	}
}
