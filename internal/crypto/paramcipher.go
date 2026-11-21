package crypto

import (
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"sort"
	"strings"
)

const (
	ParamCipherKey    = "3FC4F0D2AB50057BCE0D90D9187A22B1"
	PasswordCipherKey = "9fc5vEW3"
	EncVerV2          = "v2"
)

type ParamCipher struct {
	ZCID       string
	ZCIDExt    string
	EncryptKey string
}

func MD5Hex(input string) string {
	sum := md5.Sum([]byte(input))
	return hex.EncodeToString(sum[:])
}

func SplitParity(value string) (even string, odd string) {
	var eb, ob strings.Builder
	for i := 0; i < len(value); i++ {
		if i%2 == 0 {
			eb.WriteByte(value[i])
		} else {
			ob.WriteByte(value[i])
		}
	}
	return eb.String(), ob.String()
}

func reverseASCII(s string) string {
	b := []byte(s)
	for l, r := 0, len(b)-1; l < r; l, r = l+1, r-1 {
		b[l], b[r] = b[r], b[l]
	}
	return string(b)
}

func DeriveEncryptKey(md5HexUpper, zcid string) string {
	evenMD5, _ := SplitParity(md5HexUpper)
	evenZCID, oddZCID := SplitParity(zcid)
	revOdd := reverseASCII(oddZCID)
	if len(evenMD5) > 8 {
		evenMD5 = evenMD5[:8]
	}
	if len(evenZCID) > 12 {
		evenZCID = evenZCID[:12]
	}
	if len(revOdd) > 12 {
		revOdd = revOdd[:12]
	}
	return evenMD5 + evenZCID + revOdd
}

func RandomZCIDExt() (string, error) {
	nBig, err := rand.Int(rand.Reader, big.NewInt(7))
	if err != nil {
		return "", err
	}
	length := int(nBig.Int64()) + 6
	raw := make([]byte, (length+1)/2)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw)[:length], nil
}

func NewParamCipher(clientType int, imei string, firstLaunchTime int64, zcidExt string) (*ParamCipher, error) {
	if zcidExt == "" {
		var err error
		zcidExt, err = RandomZCIDExt()
		if err != nil {
			return nil, err
		}
	}
	seed := fmt.Sprintf("%d,%s,%d", clientType, imei, firstLaunchTime)
	encZCID, err := AESCBCEncryptZeroIV([]byte(ParamCipherKey), []byte(seed))
	if err != nil {
		return nil, err
	}
	zcid := strings.ToUpper(hex.EncodeToString(encZCID))
	key := DeriveEncryptKey(strings.ToUpper(MD5Hex(zcidExt)), zcid)
	return &ParamCipher{
		ZCID:       zcid,
		ZCIDExt:    zcidExt,
		EncryptKey: key,
	}, nil
}

func (p *ParamCipher) Params() map[string]string {
	return map[string]string{
		"zcid":     p.ZCID,
		"zcid_ext": p.ZCIDExt,
		"enc_ver":  EncVerV2,
	}
}

func (p *ParamCipher) EncodePayload(payload any) (string, error) {
	rawJSON, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	ct, err := AESCBCEncryptZeroIV([]byte(p.EncryptKey), rawJSON)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(ct), nil
}

func DecodeParamResponse(encryptKey, ciphertext string) ([]byte, error) {
	cleaned := DecodeURIComponent(ciphertext)
	raw, err := base64.StdEncoding.DecodeString(cleaned)
	if err != nil {
		raw, err = base64.StdEncoding.DecodeString(ciphertext)
		if err != nil {
			return nil, err
		}
	}
	return AESCBCDecryptZeroIV([]byte(encryptKey), raw)
}

func ComputeSignKey(action string, params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("zsecure")
	b.WriteString(action)
	for _, k := range keys {
		b.WriteString(params[k])
	}
	return MD5Hex(b.String())
}

func reverseRunes(s string) string {
	r := []rune(s)
	for l, h := 0, len(r)-1; l < h; l, h = l+1, h-1 {
		r[l], r[h] = r[h], r[l]
	}
	return string(r)
}

func EncryptPassword(phone, imei, password, salt string) (string, string, error) {
	if salt == "" {
		raw := make([]byte, 4)
		if _, err := rand.Read(raw); err != nil {
			return "", "", err
		}
		salt = hex.EncodeToString(raw)
	}
	seed := fmt.Sprintf("%s-%s-%s-%s", PasswordCipherKey, phone, imei, salt)
	sum := sha256.Sum256([]byte(seed))
	even, odd := SplitParity(strings.ToUpper(hex.EncodeToString(sum[:])))
	revOdd := reverseASCII(odd)
	if len(even) > 16 {
		even = even[:16]
	}
	if len(revOdd) > 16 {
		revOdd = revOdd[:16]
	}
	key := even + revOdd
	plain := salt + reverseRunes(password)
	ct, err := AESCBCEncryptZeroIV([]byte(key), []byte(plain))
	if err != nil {
		return "", "", err
	}
	return base64.StdEncoding.EncodeToString(ct), salt, nil
}
