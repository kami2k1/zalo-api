package crypto

import (
	"encoding/base64"
	"encoding/json"
)

func parseSessionKey(zpwEnk string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(zpwEnk)
	if err != nil {
		return nil, err
	}
	switch len(key) {
	case 16, 24, 32:
		return key, nil
	default:
		return nil, ErrInvalidKeyLength
	}
}

func ValidateSessionKey(zpwEnk string) error {
	_, err := parseSessionKey(zpwEnk)
	return err
}

func EncryptSessionString(plaintext string, zpwEnk string) (string, error) {
	key, err := parseSessionKey(zpwEnk)
	if err != nil {
		return "", err
	}
	ct, err := AESCBCEncryptZeroIV(key, []byte(plaintext))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(ct), nil
}

func EncryptSessionJSON(payload any, zpwEnk string) (string, error) {
	if s, ok := payload.(string); ok {
		return EncryptSessionString(s, zpwEnk)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return EncryptSessionString(string(raw), zpwEnk)
}

func DecryptSessionString(ciphertext string, zpwEnk string) ([]byte, error) {
	key, err := parseSessionKey(zpwEnk)
	if err != nil {
		return nil, err
	}
	cleaned := DecodeURIComponent(ciphertext)
	raw, err := base64.StdEncoding.DecodeString(cleaned)
	if err != nil {
		raw, err = base64.StdEncoding.DecodeString(ciphertext)
		if err != nil {
			return nil, err
		}
	}
	return AESCBCDecryptZeroIV(key, raw)
}
