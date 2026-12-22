// Package signal provides optional local Signal sessions and Zalo key-bundle transport.
// The local cipher uses Whisper HKDF labels and is incompatible with Zalo PC.
// The caller owns the identity store and chooses which keys to publish.
package signal

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"go.mau.fi/libsignal/ecc"
	"go.mau.fi/libsignal/keys/identity"
	"go.mau.fi/libsignal/keys/prekey"
	"go.mau.fi/libsignal/protocol"
	"go.mau.fi/libsignal/serialize"
	"go.mau.fi/libsignal/session"
	"go.mau.fi/libsignal/state/record"
	"go.mau.fi/libsignal/state/store"
	"go.mau.fi/libsignal/util/keyhelper"
	"go.mau.fi/libsignal/util/optional"
)

// KeyService is implemented by zalo.Client.E2EE.
type KeyService interface {
	GetKey(context.Context, map[string]any) (json.RawMessage, error)
	SubmitKey(context.Context, map[string]any) (json.RawMessage, error)
}

type Address struct {
	UID      string
	DeviceID uint32
}

func (a Address) address() *protocol.SignalAddress {
	return protocol.NewSignalAddress(a.UID, a.DeviceID)
}

type Device struct {
	mu    sync.Mutex
	self  Address
	db    store.SignalProtocol
	codec *serialize.Serializer
}

// New uses one exclusive store per account and device. LoadSession must return
// a fresh empty record for unknown addresses, as required by libsignal.
func New(self Address, db store.SignalProtocol) (*Device, error) {
	if self.UID == "" || db == nil || db.GetIdentityKeyPair() == nil {
		return nil, errors.New("signal: missing local identity")
	}
	return &Device{self: self, db: db, codec: serialize.NewProtoBufSerializer()}, nil
}

type PublicKey struct {
	ID  uint32 `json:"id"`
	Key []byte `json:"key"`
}

type Bundle struct {
	DeviceID uint32 `json:"deviceId"`
	PreKey   struct {
		Identity  PublicKey `json:"iKey"`
		Signed    PublicKey `json:"spKey"`
		Signature []byte    `json:"signature"`
	} `json:"preKey"`
	OneTime []PublicKey `json:"opKeys"`
}

// GenerateBundle stores the private keys locally. Use fresh, non-overlapping key IDs.
func (d *Device) GenerateBundle(ctx context.Context, signedID, firstID, count uint32) (Bundle, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var b Bundle
	if err := ctx.Err(); err != nil {
		return b, err
	}
	// The protobuf decoder interprets one-time prekey ID zero as absent.
	if firstID == 0 || count < 1 || count > 1000 || uint64(firstID)+uint64(count) > 1<<31 {
		return b, errors.New("signal: invalid prekey range")
	}
	if exists, err := d.db.ContainsSignedPreKey(ctx, signedID); err != nil {
		return b, err
	} else if exists {
		return b, errors.New("signal: signed prekey ID already in use")
	}
	for i := range count {
		if exists, err := d.db.ContainsPreKey(ctx, firstID+i); err != nil {
			return b, err
		} else if exists {
			return b, errors.New("signal: prekey ID already in use")
		}
	}
	id := d.db.GetIdentityKeyPair()
	signed, err := keyhelper.GenerateSignedPreKey(id, signedID, d.codec.SignedPreKeyRecord)
	if err != nil {
		return b, err
	}
	keys, err := keyhelper.GeneratePreKeys(int(firstID), int(firstID+count-1), d.codec.PreKeyRecord)
	if err != nil {
		return b, err
	}
	if err := ctx.Err(); err != nil {
		return b, err
	}
	if err := d.db.StoreSignedPreKey(ctx, signedID, signed); err != nil {
		return b, err
	}
	b.DeviceID = d.self.DeviceID
	b.PreKey.Identity = PublicKey{d.db.GetLocalRegistrationID(), id.PublicKey().Serialize()}
	b.PreKey.Signed = PublicKey{signedID, signed.KeyPair().PublicKey().Serialize()}
	sig := signed.Signature()
	b.PreKey.Signature = sig[:]
	for _, key := range keys {
		if err := d.db.StorePreKey(ctx, key.ID().Value, key); err != nil {
			return Bundle{}, err
		}
		b.OneTime = append(b.OneTime, PublicKey{key.ID().Value, key.KeyPair().PublicKey().Serialize()})
	}
	return b, nil
}

// Publish sends only the public bundle. It never requests session deletion.
func (b Bundle) Publish(ctx context.Context, api KeyService) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if api == nil {
		return errors.New("signal: missing key service")
	}
	parsed, err := b.decode()
	if err != nil {
		return err
	}
	if !ecc.VerifySignature(parsed.IdentityKey().PublicKey(), parsed.SignedPreKey().Serialize(), parsed.SignedPreKeySignature()) {
		return errors.New("signal: invalid signed prekey signature")
	}
	_, err = api.SubmitKey(ctx, map[string]any{"delSS": 0, "key": b})
	return err
}

func (b Bundle) decode() (*prekey.Bundle, error) {
	if len(b.PreKey.Identity.Key) != 33 || len(b.PreKey.Signed.Key) != 33 || len(b.PreKey.Signature) != 64 {
		return nil, errors.New("signal: malformed public bundle")
	}
	id, err := ecc.DecodePoint(b.PreKey.Identity.Key, 0)
	if err != nil {
		return nil, err
	}
	signed, err := ecc.DecodePoint(b.PreKey.Signed.Key, 0)
	if err != nil {
		return nil, err
	}
	opID := optional.NewEmptyUint32()
	var op ecc.ECPublicKeyable
	ids := make(map[uint32]bool, len(b.OneTime))
	for i, k := range b.OneTime {
		if k.ID == 0 || ids[k.ID] || len(k.Key) != 33 {
			return nil, errors.New("signal: invalid one-time public key")
		}
		ids[k.ID] = true
		point, err := ecc.DecodePoint(k.Key, 0)
		if err != nil {
			return nil, err
		}
		if i == 0 {
			op, opID = point, optional.NewOptionalUint32(k.ID)
		}
	}
	return prekey.NewBundle(b.PreKey.Identity.ID, b.DeviceID, opID, b.PreKey.Signed.ID, op, signed, [64]byte(b.PreKey.Signature), identity.NewKey(id)), nil
}

func (d *Device) Establish(ctx context.Context, remote Address, b Bundle) error {
	if remote.UID == "" || remote.DeviceID != b.DeviceID {
		return errors.New("signal: bundle does not match recipient")
	}
	parsed, err := b.decode()
	if err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	return session.NewBuilderFromSignal(d.db, remote.address(), d.codec).ProcessBundle(ctx, parsed)
}

func (d *Device) FetchAndEstablish(ctx context.Context, api KeyService, remote Address) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if api == nil {
		return errors.New("signal: missing key service")
	}
	if remote.UID == "" {
		return errors.New("signal: empty recipient")
	}
	raw, err := api.GetKey(ctx, map[string]any{"uid": remote.UID, "deviceId": remote.DeviceID, "isReInit": 0, "msgInfoNoti": 0, "isAutoUpgrade": 0})
	if err != nil {
		return err
	}
	var response struct {
		Keys []struct {
			UID  json.RawMessage `json:"uid"`
			Keys []Bundle        `json:"keys"`
		} `json:"keys"`
	}
	if err := json.Unmarshal(raw, &response); err != nil {
		return err
	}
	for _, row := range response.Keys {
		uid := string(row.UID)
		if len(uid) > 0 && uid[0] == '"' {
			if err := json.Unmarshal(row.UID, &uid); err != nil {
				return err
			}
		}
		if uid == remote.UID {
			for _, b := range row.Keys {
				if b.DeviceID == remote.DeviceID {
					return d.Establish(ctx, remote, b)
				}
			}
		}
	}
	return errors.New("signal: no matching device bundle")
}

func (d *Device) cipher(a Address) *session.Cipher {
	addr := a.address()
	return session.NewCipher(session.NewBuilderFromSignal(d.db, addr, d.codec), addr)
}

// Encrypt returns base64(type || serialized message) for one recipient device.
func (d *Device) Encrypt(ctx context.Context, recipient Address, plaintext []byte) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if recipient.UID == "" {
		return "", errors.New("signal: empty recipient")
	}
	msg, err := d.cipher(recipient).Encrypt(ctx, plaintext)
	if err != nil {
		return "", err
	}
	var typ byte
	switch msg.Type() {
	case protocol.PREKEY_TYPE:
		typ = 3
	case protocol.WHISPER_TYPE:
		typ = 1
	default:
		return "", errors.New("signal: unknown message type")
	}
	return base64.StdEncoding.EncodeToString(append([]byte{typ}, msg.Serialize()...)), nil
}

var ErrInvalidMessage = errors.New("signal: invalid message")

// During prekey decryption libsignal calls SaveIdentity before authenticating
// the embedded message. Defer that write to its post-verification StoreSession.
type receivingStore struct {
	store.SignalProtocol
	pending *identity.Key
}

func (s *receivingStore) SaveIdentity(_ context.Context, _ *protocol.SignalAddress, key *identity.Key) error {
	s.pending = key
	return nil
}

func (s *receivingStore) StoreSession(ctx context.Context, addr *protocol.SignalAddress, rec *record.Session) error {
	if s.pending != nil {
		if err := s.SignalProtocol.SaveIdentity(ctx, addr, s.pending); err != nil {
			return err
		}
	}
	return s.SignalProtocol.StoreSession(ctx, addr, rec)
}

func (d *Device) Decrypt(ctx context.Context, sender Address, encoded string) (out []byte, err error) {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(data) < 3 || sender.UID == "" {
		return nil, ErrInvalidMessage
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	defer func() {
		if recover() != nil {
			out = nil
			err = ErrInvalidMessage
		}
	}()
	switch data[0] {
	case 3:
		msg, err := protocol.NewPreKeySignalMessageFromBytes(data[1:], d.codec.PreKeySignalMessage, d.codec.SignalMessage)
		if err != nil {
			return nil, err
		}
		addr := sender.address()
		staged := &receivingStore{SignalProtocol: d.db}
		builder := session.NewBuilderFromSignal(staged, addr, d.codec)
		return session.NewCipher(builder, addr).DecryptMessage(ctx, msg)
	case 1:
		msg, err := protocol.NewSignalMessageFromBytes(data[1:], d.codec.SignalMessage)
		if err != nil {
			return nil, err
		}
		return d.cipher(sender).Decrypt(ctx, msg)
	default:
		return nil, fmt.Errorf("%w: type %d", ErrInvalidMessage, data[0])
	}
}
