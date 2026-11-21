package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"sync"
)

const (
	wsIVBytes        = 16
	wsAADBytes       = 16
	wsTagBytes       = 16
	wsMinCipherBytes = wsIVBytes + wsAADBytes + wsTagBytes
)

var (
	ErrMissingWSKey    = errors.New("crypto: missing websocket cipher key")
	ErrInvalidWSCipher = errors.New("crypto: invalid websocket ciphertext")
)

type WSCipher struct {
	mu  sync.RWMutex
	key []byte
}

func NewWSCipher() *WSCipher {
	return &WSCipher{}
}

func (w *WSCipher) SetKeyBase64(keyBase64 string) error {
	decoded, err := base64.StdEncoding.DecodeString(keyBase64)
	if err != nil {
		return err
	}
	switch len(decoded) {
	case 16, 24, 32:
	default:
		return ErrInvalidKeyLength
	}
	w.mu.Lock()
	w.key = decoded
	w.mu.Unlock()
	return nil
}

func (w *WSCipher) HasKey() bool {
	w.mu.RLock()
	ok := len(w.key) > 0
	w.mu.RUnlock()
	return ok
}

func (w *WSCipher) Reset() {
	w.mu.Lock()
	w.key = nil
	w.mu.Unlock()
}

func (w *WSCipher) DecryptBase64(dataBase64 string) ([]byte, error) {
	w.mu.RLock()
	key := w.key
	w.mu.RUnlock()
	if len(key) == 0 {
		return nil, ErrMissingWSKey
	}
	cleaned := DecodeURIComponent(dataBase64)
	raw, err := base64.StdEncoding.DecodeString(cleaned)
	if err != nil {
		raw, err = base64.StdEncoding.DecodeString(dataBase64)
		if err != nil {
			return nil, err
		}
	}
	if len(raw) < wsMinCipherBytes {
		return nil, ErrInvalidWSCipher
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCMWithNonceSize(block, wsIVBytes)
	if err != nil {
		return nil, err
	}
	iv := raw[:wsIVBytes]
	aad := raw[wsIVBytes : wsIVBytes+wsAADBytes]
	tagged := raw[wsIVBytes+wsAADBytes:]
	return gcm.Open(nil, iv, tagged, aad)
}
