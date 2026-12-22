package crypto

import (
	"encoding/base64"
	"testing"
)

// Independent fixtures from Node's node:crypto createCipheriv, using the
// synthetic ASCII key "0123456789abcdef". CBC uses zero IV and PKCS#7.
// GCM uses IV 00..0f, AAD 10..1f and a 16-byte tag, in PC wire order.
func TestPCTransportVectors(t *testing.T) {
	const key = "MDEyMzQ1Njc4OWFiY2RlZg=="
	ws := NewWSCipher()
	if err := ws.SetKeyBase64(key); err != nil {
		t.Fatal(err)
	}
	for _, v := range []struct{ name, plain, uri, cbc, gcm string }{
		{"empty", "", "", "N3Ii4GGpJMWRzZwn6hY+1A==", "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh80vSO0S5AFhxMuqFySaOjY"},
		{"unicode", "Xin chào 😀 +/%?&=!'()*", "Xin%20ch%C3%A0o%20%F0%9F%98%80%20%2B%2F%25%3F%26%3D!'()*", "p4sb/iDzDgoe/eSj4AaxRzghaGRJ1rcAIKhcM3qHCvI=", "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh/NgeEr9EzwXszz/9wMaOgSgv1G5B0YShRToW4WMbFlkDXmf2GbI1d+k+4="},
	} {
		t.Run(v.name, func(t *testing.T) {
			if EncodeURIComponent(v.plain) != v.uri || DecodeURIComponent(v.uri) != v.plain {
				t.Error("URI encoding differs from JavaScript")
			}
			if got, err := EncryptSessionString(v.plain, key); err != nil || got != v.cbc {
				t.Fatalf("CBC encode: %q, %v", got, err)
			}
			if got, err := DecryptSessionString(EncodeURIComponent(v.cbc), key); err != nil || string(got) != v.plain {
				t.Fatalf("CBC decode: %q, %v", got, err)
			}
			if got, err := ws.DecryptBase64(EncodeURIComponent(v.gcm)); err != nil || string(got) != v.plain {
				t.Fatalf("GCM decode: %q, %v", got, err)
			}
			raw, err := base64.StdEncoding.DecodeString(v.gcm)
			if err != nil {
				t.Fatal(err)
			}
			for _, i := range []int{0, 16, 32, len(raw) - 1} {
				raw[i] ^= 1
				if _, err := ws.DecryptBase64(base64.StdEncoding.EncodeToString(raw)); err == nil {
					t.Errorf("changed GCM byte %d accepted", i)
				}
				raw[i] ^= 1
			}
		})
	}
}
