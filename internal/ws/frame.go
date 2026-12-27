package ws

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/kami2k1/zalo-api/internal/crypto"
)

const (
	DefaultVersion              uint8  = 1
	CmdAuthen                   uint16 = 1
	CmdPing                     uint16 = 2
	CmdPingActive               uint16 = 4
	SubKeepAlive                uint8  = 1
	SubKeepActive               uint8  = 2
	CmdPushOneOne               uint16 = 501
	CmdOfflineOneOne            uint16 = 510
	CmdOfflineGroup             uint16 = 511
	CmdOfflineE2EEOneOne        uint16 = 513
	CmdOfflineE2EEGroupMsg      uint16 = 514
	CmdOfflineE2EEWeb           uint16 = 515
	CmdOfflineE2EESession       uint16 = 516
	CmdOfflineE2EESessionWeb    uint16 = 517
	CmdOfflineAckOneOne         uint16 = 518
	CmdOfflineAckGroup          uint16 = 519
	CmdPushGroup                uint16 = 521
	CmdHasMessage               uint16 = 533
	CmdPushMissMessage          uint16 = 534
	CmdAckOneOne                uint16 = 557
	CmdAckGroup                 uint16 = 558
	CmdGetMessage               uint16 = 570
	CmdGetLastDeliverSeen       uint16 = 577
	CmdGetLastSeenChatContainer uint16 = 578
	CmdGetLastSeenReact         uint16 = 614
	CmdSyncMessageRequest       uint16 = 590
	CmdSyncMessageAckDelete     uint16 = 591
	CmdSyncMessageMobileWakeUp  uint16 = 592
	CmdOfflineControl           uint16 = 603
	CmdOfflineVoIP              uint16 = 604
	CmdOfflineReactOneOne       uint16 = 610
	CmdOfflineReactGroup        uint16 = 611
	CmdOfflineBackupOneOne      uint16 = 710
	CmdOfflineBackupGroup       uint16 = 711
	CmdOfflineBackupE2EEOneOne  uint16 = 713
	CmdOfflineBackupE2EEWeb     uint16 = 715
)

const (
	EncryptTypePlain             = 0
	EncryptTypeInflateOnly       = 1
	EncryptTypeDecryptAndInflate = 2
	EncryptTypeDecryptOnly       = 3
)

var ErrInvalidFrame = errors.New("zalo ws: invalid frame")

type Frame struct {
	Version uint8
	Cmd     uint16
	SubCmd  uint8
	Body    []byte
}

type Envelope struct {
	Version   uint8           `json:"version,omitempty"`
	Cmd       uint16          `json:"cmd,omitempty"`
	SubCmd    uint8           `json:"subCmd,omitempty"`
	ErrorCode int             `json:"error_code,omitempty"`
	Error     int             `json:"error,omitempty"`
	Key       string          `json:"key,omitempty"`
	Encrypt   int             `json:"encrypt,omitempty"`
	Data      json.RawMessage `json:"data,omitempty"`
}

func DecodeFrame(data []byte) (Frame, error) {
	if len(data) < 4 {
		return Frame{}, ErrInvalidFrame
	}
	return Frame{
		Version: data[0],
		Cmd:     binary.LittleEndian.Uint16(data[1:3]),
		SubCmd:  data[3],
		Body:    append([]byte(nil), data[4:]...),
	}, nil
}

func EncodeFrame(frame Frame) []byte {
	out := make([]byte, 4+len(frame.Body))
	out[0] = frame.Version
	binary.LittleEndian.PutUint16(out[1:3], frame.Cmd)
	out[3] = frame.SubCmd
	copy(out[4:], frame.Body)
	return out
}

func EncodeEnvelope(env Envelope) ([]byte, error) {
	if env.Version == 0 {
		env.Version = DefaultVersion
	}
	if env.Key != "" || env.Encrypt != 0 || env.ErrorCode != 0 || env.Error != 0 {
		body, err := json.Marshal(env)
		if err != nil {
			return nil, err
		}
		return EncodeFrame(Frame{Version: env.Version, Cmd: env.Cmd, SubCmd: env.SubCmd, Body: body}), nil
	}
	body := []byte(env.Data)
	if len(body) == 0 {
		body = []byte("{}")
	}
	return EncodeFrame(Frame{Version: env.Version, Cmd: env.Cmd, SubCmd: env.SubCmd, Body: body}), nil
}

func DecodeEnvelope(frame Frame) (Envelope, error) {
	var env Envelope
	if err := json.Unmarshal(frame.Body, &env); err != nil {
		return Envelope{}, err
	}
	if env.Version == 0 {
		env.Version = frame.Version
	}
	if env.Cmd == 0 {
		env.Cmd = frame.Cmd
	}
	if env.SubCmd == 0 {
		env.SubCmd = frame.SubCmd
	}
	if len(env.Data) == 0 && env.Key == "" && len(frame.Body) > 0 {
		env.Data = append(json.RawMessage(nil), frame.Body...)
	}
	return env, nil
}

func DecodePayload(cipher *crypto.WSCipher, data []byte, encryptType int) ([]byte, error) {
	switch encryptType {
	case EncryptTypePlain:
		return decodePlainData(data)
	case EncryptTypeInflateOnly:
		encoded, err := encodedBytes(data)
		if err != nil {
			return nil, err
		}
		return inflate(encoded)
	case EncryptTypeDecryptAndInflate:
		payload, err := decrypt(cipher, data)
		if err != nil {
			return nil, err
		}
		return inflate(payload)
	case EncryptTypeDecryptOnly:
		return decrypt(cipher, data)
	default:
		return nil, fmt.Errorf("zalo ws: unsupported encrypt type %d", encryptType)
	}
}

func EncodePing(eventID int64) ([]byte, error) {
	data, err := json.Marshal(map[string]int64{"eventId": eventID})
	if err != nil {
		return nil, err
	}
	return EncodeEnvelope(Envelope{Version: DefaultVersion, Cmd: CmdPing, SubCmd: SubKeepAlive, Data: data})
}

func SocketURL(raw string, now time.Time) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if u.Scheme != "wss" || u.Host == "" || u.User != nil {
		return "", errors.New("zalo ws: endpoint must be a valid wss URL")
	}
	ts := fmt.Sprint(now.UnixMilli())
	if u.RawQuery == "" {
		u.RawQuery = "t=" + ts
	} else {
		u.RawQuery = u.RawQuery + "&t=" + ts
	}
	return u.String(), nil
}

func ParseAuthen(frame Frame, cipher *crypto.WSCipher) (Envelope, []byte, error) {
	if frame.Cmd != CmdAuthen {
		return Envelope{}, nil, fmt.Errorf("zalo ws: expected AUTHEN frame, got %d", frame.Cmd)
	}
	env, err := DecodeEnvelope(frame)
	if err != nil {
		return Envelope{}, nil, err
	}
	if env.ErrorCode != 0 || env.Error != 0 {
		return env, nil, fmt.Errorf("zalo ws: AUTHEN rejected (error_code=%d error=%d)", env.ErrorCode, env.Error)
	}
	if env.Key == "" {
		return env, nil, errors.New("zalo ws: AUTHEN response missing cipher key")
	}
	if err := cipher.SetKeyBase64(env.Key); err != nil {
		return env, nil, fmt.Errorf("zalo ws: set cipher key: %w", err)
	}
	data, err := encodedData(env.Data)
	if err != nil {
		return env, nil, err
	}
	payload, err := DecodePayload(cipher, data, env.Encrypt)
	if err != nil {
		return env, nil, err
	}
	var authStatus struct {
		ErrorCode int             `json:"error_code"`
		Data      json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(payload, &authStatus); err != nil {
		return env, nil, err
	}
	if authStatus.ErrorCode != 0 {
		return env, payload, fmt.Errorf("zalo ws: AUTHEN rejected (error_code=%d)", authStatus.ErrorCode)
	}
	return env, payload, nil
}

func encodedData(raw json.RawMessage) ([]byte, error) {
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return []byte(text), nil
	}
	if len(raw) == 0 {
		return nil, ErrInvalidFrame
	}
	return append([]byte(nil), raw...), nil
}

func encodedBytes(data []byte) ([]byte, error) {
	var text string
	if json.Unmarshal(data, &text) == nil {
		return base64.StdEncoding.DecodeString(percentDecodeBase64(text))
	}
	return base64.StdEncoding.DecodeString(percentDecodeBase64(string(data)))
}

func decodePlainData(data []byte) ([]byte, error) {
	return append([]byte(nil), data...), nil
}

func decrypt(cipher *crypto.WSCipher, data []byte) ([]byte, error) {
	if cipher == nil {
		return nil, crypto.ErrMissingWSKey
	}
	return cipher.DecryptBase64(percentDecodeBase64(string(data)))
}

func percentDecodeBase64(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if !strings.Contains(trimmed, "%") {
		return trimmed
	}
	if decoded, err := url.PathUnescape(trimmed); err == nil {
		return decoded
	}
	return trimmed
}

func inflate(data []byte) ([]byte, error) {
	if len(data) >= 2 && data[0] == 0x1f && data[1] == 0x8b {
		gr, err := gzip.NewReader(bytes.NewReader(data))
		if err == nil {
			defer gr.Close()
			if out, err := readDecompressed(gr); err == nil {
				return out, nil
			}
		}
	}
	if zr, err := zlib.NewReader(bytes.NewReader(data)); err == nil {
		defer zr.Close()
		if out, err := readDecompressed(zr); err == nil {
			return out, nil
		}
	}
	fr := flate.NewReader(bytes.NewReader(data))
	defer fr.Close()
	if out, err := readDecompressed(fr); err == nil {
		return out, nil
	}
	if len(data) > 0 && (data[0] == '{' || data[0] == '[') {
		return append([]byte(nil), data...), nil
	}
	return nil, errors.New("zalo ws: failed to decompress payload")
}

func readDecompressed(r io.Reader) ([]byte, error) {
	var out bytes.Buffer
	if _, err := io.Copy(&out, io.LimitReader(r, 32<<20)); err != nil {
		return nil, err
	}
	if out.Len() >= 32<<20 {
		return nil, errors.New("zalo ws: decompressed payload exceeds limit")
	}
	return out.Bytes(), nil
}

func WithLanguage(rawURL string, language string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	if u.Scheme != "https" || u.Host == "" || u.User != nil {
		return "", errors.New("zalo ws: poll URL must be HTTPS")
	}
	q := u.Query()
	if language == "" {
		language = "vi"
	}
	q.Set("lang", strings.ToLower(language))
	u.RawQuery = q.Encode()
	return u.String(), nil
}
