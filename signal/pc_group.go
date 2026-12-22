package signal

import (
	"bytes"
	"encoding/base64"
	"strconv"
	"strings"

	"go.mau.fi/libsignal/serialize"
)

// PCGroupInit is the inner data object of command 561, excluding reqId.
// It carries a pairwise ciphertext for one recipient device. No API is called.
type PCGroupInit struct {
	Type     uint8           `json:"type"`
	UIDTo    string          `json:"uidTo"`
	Data     []PCGroupDevice `json:"data"`
	ThreadID string          `json:"tId"`
}

type PCGroupDevice struct {
	DeviceID uint32 `json:"deviceId"`
	Data     string `json:"data"`
	TS       *int64 `json:"ts,omitempty"`
}

const (
	PCGroupCreate   uint8 = 0
	PCGroupReinit   uint8 = 1
	PCGroupResponse uint8 = 2
	pcGroupType           = 4
	pcGroupVersion        = 0x33
)

// BuildPCGroupInit formats command 561 around an already encrypted PC
// packet. It checks the type and version prefix only. The caller must provide
// compatible pairwise encryption and authenticate the recipient separately.
// Device.Encrypt uses different HKDF labels and cannot produce that packet.
func BuildPCGroupInit(group string, peer Address, kind uint8, ts *int64, packet string) (PCGroupInit, error) {
	thread := strings.TrimPrefix(group, "g")
	id, err := strconv.ParseUint(thread, 10, 64)
	if err != nil || id == 0 || peer.UID == "" || (peer.DeviceID > 3 && peer.DeviceID != 6) || kind > PCGroupResponse {
		return PCGroupInit{}, ErrInvalidMessage
	}
	raw, err := base64.StdEncoding.DecodeString(packet)
	if err != nil || len(raw) < 3 || (raw[0] != 1 && raw[0] != 3) || raw[1] != pcGroupVersion {
		return PCGroupInit{}, ErrInvalidMessage
	}
	return PCGroupInit{
		UIDTo: peer.UID, ThreadID: thread, Type: kind,
		Data: []PCGroupDevice{{DeviceID: peer.DeviceID, Data: packet, TS: ts}},
	}, nil
}

// ValidPCDistribution checks a decoded sender key distribution's structure.
// It neither authenticates nor imports the distribution.
func ValidPCDistribution(raw []byte) bool {
	if len(raw) < 2 || raw[0] != pcGroupVersion {
		return false
	}
	codec := serialize.ProtoBufSenderKeyDistributionMessageSerializer{}
	msg, err := codec.Deserialize(raw)
	return err == nil && msg.ID <= 0xffff && len(msg.ChainKey) == 32 &&
		len(msg.SigningKey) == 33 && msg.SigningKey[0] == 5 && bytes.Equal(codec.Serialize(msg), raw)
}

// EncodePCGroupMessage wraps a signed PC SenderKeyMessage in base64(type || raw).
// Framing alone cannot convert EncryptGroup output to a PC ciphertext.
func EncodePCGroupMessage(raw []byte) (string, error) {
	if !validPCGroupMessage(raw) {
		return "", ErrInvalidMessage
	}
	return base64.StdEncoding.EncodeToString(append([]byte{pcGroupType}, raw...)), nil
}

// DecodePCGroupMessage checks framing only. Its output still requires signature
// verification and decryption by a compatible PC group cipher.
func DecodePCGroupMessage(packet string) ([]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(packet)
	if err != nil || len(raw) == 0 || raw[0] != pcGroupType || !validPCGroupMessage(raw[1:]) {
		return nil, ErrInvalidMessage
	}
	return raw[1:], nil
}

func validPCGroupMessage(raw []byte) bool {
	if len(raw) < 1+16+64 || raw[0] != pcGroupVersion {
		return false
	}
	codec := serialize.ProtoBufSenderKeyMessageSerializer{}
	msg, err := codec.Deserialize(raw)
	return err == nil && msg.ID <= 0xffff && len(msg.CipherText) > 0 &&
		len(msg.CipherText)%16 == 0 && bytes.Equal(codec.Serialize(msg), raw)
}
