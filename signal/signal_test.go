package signal

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

type fakeKeys struct{ public json.RawMessage }

func (s *fakeKeys) SubmitKey(ctx context.Context, params map[string]any) (json.RawMessage, error) {
	if params["delSS"] != 0 {
		return nil, errors.New("unexpected session deletion")
	}
	data, err := json.Marshal(params["key"])
	s.public = data
	return nil, err
}
func (s *fakeKeys) GetKey(ctx context.Context, params map[string]any) (json.RawMessage, error) {
	if params["uid"] != "9000000000000000123" || params["deviceId"] != uint32(2) {
		return nil, errors.New("wrong address")
	}
	return json.RawMessage(fmt.Sprintf(`{"keys":[{"uid":9000000000000000123,"keys":[%s]}]}`, s.public)), nil
}

func pair(t *testing.T) (context.Context, *Device, *Device) {
	t.Helper()
	ctx := context.Background()
	a, err := NewEphemeral(Address{"42", 1})
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewEphemeral(Address{"9000000000000000123", 2})
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := b.GenerateBundle(ctx, 17, 100, 4)
	if err != nil || len(bundle.OneTime) != 4 {
		t.Fatalf("bundle %d: %v", len(bundle.OneTime), err)
	}
	s := new(fakeKeys)
	if err := bundle.Publish(ctx, s); err != nil {
		t.Fatal(err)
	}
	if err := a.FetchAndEstablish(ctx, s, b.self); err != nil {
		t.Fatal(err)
	}
	return ctx, a, b
}

func TestPairwiseRoundTrip(t *testing.T) {
	ctx, a, b := pair(t)
	for i := 0; i < 8; i++ {
		plain := fmt.Sprintf("xin chào %d", i)
		packet, err := a.Encrypt(ctx, b.self, []byte(plain))
		if err != nil {
			t.Fatal(err)
		}
		raw, err := base64.StdEncoding.DecodeString(packet)
		if err != nil {
			t.Fatal(err)
		}
		if (i == 0 && raw[0] != 3) || (i > 0 && raw[0] != 1) {
			t.Fatalf("wire type %d", raw[0])
		}
		got, err := b.Decrypt(ctx, a.self, packet)
		if err != nil || string(got) != plain {
			t.Fatalf("round %d: %v", i, err)
		}
		if _, err = b.Decrypt(ctx, a.self, packet); err == nil {
			t.Fatal("accepted duplicate")
		}
		a, b = b, a
	}
}
func TestTrustAndSignature(t *testing.T) {
	ctx, a, b := pair(t)
	changed, err := NewEphemeral(b.self)
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := changed.GenerateBundle(ctx, 2, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Establish(ctx, b.self, bundle); err == nil {
		t.Fatal("identity silently replaced")
	}
	stranger, err := NewEphemeral(Address{"123", 0})
	if err != nil {
		t.Fatal(err)
	}
	bundle.PreKey.Signature[0] ^= 1
	if err := stranger.Establish(ctx, b.self, bundle); err == nil {
		t.Fatal("invalid signature accepted")
	}
	if _, err := b.GenerateBundle(ctx, 17, 10, 5); err == nil {
		t.Fatal("signed key ID reused")
	}
	for _, raw := range []string{"", "?", "AwAA", "AQAA"} {
		if _, err := b.Decrypt(ctx, a.self, raw); err == nil {
			t.Fatal("malformed packet accepted")
		}
	}
}
func TestSenderKeyRoundTrip(t *testing.T) {
	ctx, a, b := pair(t)
	packet, err := a.ShareGroupKey(ctx, "g42", b.self)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.AcceptGroupKey(ctx, "g42", a.self, packet); err != nil {
		t.Fatal(err)
	}
	encrypted, err := a.EncryptGroup(ctx, "g42", []byte("hello group"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = b.DecryptGroup(ctx, "g43", a.self, encrypted); err == nil {
		t.Fatal("wrong group accepted")
	}
	bad := append([]byte(nil), encrypted...)
	bad[len(bad)-1] ^= 1
	if _, err := b.DecryptGroup(ctx, "g42", a.self, bad); err == nil {
		t.Fatal("accepted damaged group signature")
	}
	plain, err := b.DecryptGroup(ctx, "g42", a.self, encrypted)
	if err != nil || string(plain) != "hello group" {
		t.Fatalf("decrypt: %v", err)
	}
	if _, err := b.DecryptGroup(ctx, "g42", a.self, encrypted); err == nil {
		t.Fatal("accepted duplicate group message")
	}
}

func TestCancelledOperations(t *testing.T) {
	ctx, a, b := pair(t)
	bundle, err := b.GenerateBundle(ctx, 18, 200, 2)
	if err != nil {
		t.Fatal(err)
	}
	cancelled, stop := context.WithCancel(ctx)
	stop()
	keys := new(fakeKeys)
	if err := bundle.Publish(cancelled, keys); !errors.Is(err, context.Canceled) || keys.public != nil {
		t.Errorf("cancelled publish: %v", err)
	}
	if err := a.FetchAndEstablish(cancelled, keys, b.self); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled fetch: %v", err)
	}
	if err := a.Establish(cancelled, b.self, bundle); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled establish: %v", err)
	}
	if _, err := a.ShareGroupKey(cancelled, "g42", b.self); !errors.Is(err, context.Canceled) || len(a.db.(*memory).groups) != 0 {
		t.Errorf("cancelled sharing modified local state or returned wrong error: %v", err)
	}
	packet, err := a.ShareGroupKey(ctx, "g42", b.self)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.AcceptGroupKey(ctx, "g42", a.self, packet); err != nil {
		t.Fatal(err)
	}
	if _, err := a.EncryptGroup(cancelled, "g42", []byte("test")); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled group encryption: %v", err)
	}
	msg, err := a.EncryptGroup(ctx, "g42", []byte("test"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.DecryptGroup(cancelled, "g42", a.self, msg); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled group decryption: %v", err)
	}
	if plain, err := b.DecryptGroup(ctx, "g42", a.self, msg); err != nil || string(plain) != "test" {
		t.Fatalf("cancelled operation consumed message: %v", err)
	}
}

func TestInvalidKeyInputs(t *testing.T) {
	ctx, a, b := pair(t)
	if _, err := a.ShareGroupKey(ctx, strings.Repeat("g", 256), b.self); err == nil || len(a.db.(*memory).groups) != 0 {
		t.Error("oversize group created a sender key")
	}
	if _, err := b.GenerateBundle(ctx, 18, 0, 1); err == nil {
		t.Error("prekey ID zero cannot be represented by the serializer")
	}
	bundle, err := b.GenerateBundle(ctx, 19, 200, 2)
	if err != nil {
		t.Fatal(err)
	}
	keys := new(fakeKeys)
	bundle.OneTime[1].Key = nil
	if err := bundle.Publish(ctx, keys); err == nil || keys.public != nil {
		t.Error("sent malformed one-time key")
	}
	bundle.OneTime = bundle.OneTime[:1]
	bundle.PreKey.Signature[0] ^= 1
	if err := bundle.Publish(ctx, keys); err == nil || keys.public != nil {
		t.Error("sent malformed signature")
	}
}

func TestTamperedFirstMessageDoesNotCommitIdentity(t *testing.T) {
	ctx, a, b := pair(t)
	packet, err := a.Encrypt(ctx, b.self, []byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(packet)
	if err != nil {
		t.Fatal(err)
	}
	msg, err := b.codec.PreKeySignalMessage.Deserialize(raw[1:])
	if err != nil {
		t.Fatal(err)
	}
	msg.Message[len(msg.Message)-1] ^= 1
	damaged := append([]byte{3}, b.codec.PreKeySignalMessage.Serialize(msg)...)
	if _, err := b.Decrypt(ctx, a.self, base64.StdEncoding.EncodeToString(damaged)); err == nil {
		t.Fatal("accepted damaged first message")
	}
	db := b.db.(*memory)
	if len(db.trusted) != 0 || len(db.sessions) != 0 || len(db.ones) != 4 {
		t.Error("failed decryption modified identity, session or prekey store")
	}
	if plain, err := b.Decrypt(ctx, a.self, packet); err != nil || string(plain) != "hello" {
		t.Fatalf("could not process original message: %v", err)
	}
	if len(db.trusted) != 1 || len(db.sessions) != 1 || len(db.ones) != 3 {
		t.Error("successful decryption did not update local state")
	}
}
