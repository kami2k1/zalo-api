package signal

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"math/big"

	group "go.mau.fi/libsignal/groups/state/record"
	"go.mau.fi/libsignal/keys/identity"
	"go.mau.fi/libsignal/protocol"
	"go.mau.fi/libsignal/serialize"
	"go.mau.fi/libsignal/signalerror"
	"go.mau.fi/libsignal/state/record"
	"go.mau.fi/libsignal/util/keyhelper"
)

// NewEphemeral creates an in-memory test device. Do not register its disposable
// identity for a real account. Use New with a durable store for deployments.
func NewEphemeral(self Address) (*Device, error) {
	pair, err := keyhelper.GenerateIdentityKeyPair()
	if err != nil {
		return nil, err
	}
	id, err := rand.Int(rand.Reader, big.NewInt(16380))
	if err != nil {
		return nil, err
	}
	return New(self, &memory{
		pair: pair, reg: uint32(id.Uint64() + 1), codec: serialize.NewProtoBufSerializer(),
		trusted: make(map[Address][]byte), sessions: make(map[Address][]byte),
		signed: make(map[uint32]*record.SignedPreKey), ones: make(map[uint32]*record.PreKey), groups: make(map[groupKey][]byte),
	})
}

type groupKey struct {
	group  string
	sender Address
}

type memory struct {
	pair     *identity.KeyPair
	reg      uint32
	codec    *serialize.Serializer
	trusted  map[Address][]byte
	ones     map[uint32]*record.PreKey
	signed   map[uint32]*record.SignedPreKey
	sessions map[Address][]byte
	groups   map[groupKey][]byte
}

func addressOf(a *protocol.SignalAddress) Address       { return Address{a.Name(), a.DeviceID()} }
func (m *memory) GetIdentityKeyPair() *identity.KeyPair { return m.pair }
func (m *memory) GetLocalRegistrationID() uint32        { return m.reg }
func (m *memory) IsTrustedIdentity(_ context.Context, a *protocol.SignalAddress, k *identity.Key) (bool, error) {
	known, ok := m.trusted[addressOf(a)]
	return !ok || bytes.Equal(known, k.Serialize()), nil
}
func (m *memory) SaveIdentity(ctx context.Context, a *protocol.SignalAddress, k *identity.Key) error {
	if ok, _ := m.IsTrustedIdentity(ctx, a, k); !ok {
		return signalerror.ErrUntrustedIdentity
	}
	m.trusted[addressOf(a)] = k.Serialize()
	return nil
}

func (m *memory) LoadPreKey(_ context.Context, id uint32) (*record.PreKey, error) {
	if m.ones[id] == nil {
		return nil, errors.New("signal: missing one-time prekey")
	}
	return m.ones[id], nil
}
func (m *memory) StorePreKey(_ context.Context, id uint32, k *record.PreKey) error {
	m.ones[id] = k
	return nil
}
func (m *memory) ContainsPreKey(_ context.Context, id uint32) (bool, error) {
	return m.ones[id] != nil, nil
}
func (m *memory) RemovePreKey(_ context.Context, id uint32) error { delete(m.ones, id); return nil }

func (m *memory) LoadSignedPreKey(_ context.Context, id uint32) (*record.SignedPreKey, error) {
	if m.signed[id] == nil {
		return nil, errors.New("signal: missing signed prekey")
	}
	return m.signed[id], nil
}
func (m *memory) LoadSignedPreKeys(context.Context) ([]*record.SignedPreKey, error) {
	out := make([]*record.SignedPreKey, 0, len(m.signed))
	for _, k := range m.signed {
		out = append(out, k)
	}
	return out, nil
}
func (m *memory) StoreSignedPreKey(_ context.Context, id uint32, k *record.SignedPreKey) error {
	m.signed[id] = k
	return nil
}
func (m *memory) ContainsSignedPreKey(_ context.Context, id uint32) (bool, error) {
	return m.signed[id] != nil, nil
}
func (m *memory) RemoveSignedPreKey(_ context.Context, id uint32) error {
	delete(m.signed, id)
	return nil
}

func (m *memory) LoadSession(_ context.Context, a *protocol.SignalAddress) (*record.Session, error) {
	if data := m.sessions[addressOf(a)]; data != nil {
		return record.NewSessionFromBytes(data, m.codec.Session, m.codec.State)
	}
	return record.NewSession(m.codec.Session, m.codec.State), nil
}
func (m *memory) GetSubDeviceSessions(_ context.Context, name string) ([]uint32, error) {
	var out []uint32
	for a := range m.sessions {
		if a.UID == name {
			out = append(out, a.DeviceID)
		}
	}
	return out, nil
}
func (m *memory) StoreSession(_ context.Context, a *protocol.SignalAddress, r *record.Session) error {
	m.sessions[addressOf(a)] = r.Serialize()
	return nil
}
func (m *memory) ContainsSession(_ context.Context, a *protocol.SignalAddress) (bool, error) {
	return m.sessions[addressOf(a)] != nil, nil
}
func (m *memory) DeleteSession(_ context.Context, a *protocol.SignalAddress) error {
	delete(m.sessions, addressOf(a))
	return nil
}
func (m *memory) DeleteAllSessions(context.Context) error { clear(m.sessions); return nil }
func (m *memory) LoadSenderKey(_ context.Context, n *protocol.SenderKeyName) (*group.SenderKey, error) {
	if data := m.groups[groupKey{n.GroupID(), addressOf(n.Sender())}]; data != nil {
		return group.NewSenderKeyFromBytes(data, m.codec.SenderKeyRecord, m.codec.SenderKeyState)
	}
	return group.NewSenderKey(m.codec.SenderKeyRecord, m.codec.SenderKeyState), nil
}
func (m *memory) StoreSenderKey(_ context.Context, n *protocol.SenderKeyName, r *group.SenderKey) error {
	m.groups[groupKey{n.GroupID(), addressOf(n.Sender())}] = r.Serialize()
	return nil
}
