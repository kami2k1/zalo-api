package signal

import (
	"context"
	"errors"

	"go.mau.fi/libsignal/groups"
	"go.mau.fi/libsignal/protocol"
)

// ShareGroupKey seals a sender-key distribution message for one established peer.
// Both the group name and the sender key travel inside the pairwise session.
func (d *Device) ShareGroupKey(ctx context.Context, group string, peer Address) (string, error) {
	if group == "" || peer.UID == "" || peer == d.self {
		return "", ErrInvalidMessage
	}
	if len(group) > 255 {
		return "", errors.New("signal: group name too long")
	}
	d.mu.Lock()
	if err := ctx.Err(); err != nil {
		d.mu.Unlock()
		return "", err
	}
	builder := groups.NewGroupSessionBuilder(d.db, d.codec)
	m, err := builder.Create(ctx, protocol.NewSenderKeyName(group, d.self.address()))
	d.mu.Unlock()
	if err != nil {
		return "", err
	}
	data := append([]byte{byte(len(group))}, group...)
	return d.Encrypt(ctx, peer, append(data, m.Serialize()...))
}

func (d *Device) AcceptGroupKey(ctx context.Context, group string, sender Address, packet string) (err error) {
	if sender == d.self || group == "" || len(group) > 255 {
		return ErrInvalidMessage
	}
	raw, err := d.Decrypt(ctx, sender, packet)
	if err != nil {
		return err
	}
	if len(raw) <= 1+len(group) || int(raw[0]) != len(group) || string(raw[1:1+len(group)]) != group {
		return ErrInvalidMessage
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	defer func() {
		if recover() != nil {
			err = ErrInvalidMessage
		}
	}()
	key, err := d.codec.SenderKeyDistributionMessage.Deserialize(raw[1+len(group):])
	if err != nil || len(key.ChainKey) != 32 || len(key.SigningKey) != 33 {
		return ErrInvalidMessage
	}
	msg, err := protocol.NewSenderKeyDistributionMessageFromStruct(key, d.codec.SenderKeyDistributionMessage)
	if err != nil {
		return err
	}
	return groups.NewGroupSessionBuilder(d.db, d.codec).Process(ctx, protocol.NewSenderKeyName(group, sender.address()), msg)
}

func (d *Device) groupCipher(ctx context.Context, group string, sender Address) (*groups.GroupCipher, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if group == "" || len(group) > 255 || sender.UID == "" {
		return nil, ErrInvalidMessage
	}
	name := protocol.NewSenderKeyName(group, sender.address())
	key, err := d.db.LoadSenderKey(ctx, name)
	if err != nil {
		return nil, err
	}
	if key == nil || key.IsEmpty() {
		return nil, errors.New("signal: no group sender key")
	}
	return groups.NewGroupCipher(groups.NewGroupSessionBuilder(d.db, d.codec), name, d.db), nil
}

func (d *Device) EncryptGroup(ctx context.Context, group string, plain []byte) ([]byte, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	cipher, err := d.groupCipher(ctx, group, d.self)
	if err != nil {
		return nil, err
	}
	msg, err := cipher.Encrypt(ctx, plain)
	if err != nil {
		return nil, err
	}
	return msg.SignedSerialize(), nil
}

func (d *Device) DecryptGroup(ctx context.Context, group string, sender Address, raw []byte) (out []byte, err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(raw) < 66 {
		return nil, ErrInvalidMessage
	}
	defer func() {
		if recover() != nil {
			out = nil
			err = ErrInvalidMessage
		}
	}()
	cipher, err := d.groupCipher(ctx, group, sender)
	if err != nil {
		return nil, err
	}
	msg, err := protocol.NewSenderKeyMessageFromBytes(raw, d.codec.SenderKeyMessage)
	if err != nil {
		return nil, err
	}
	return cipher.Decrypt(ctx, msg)
}
