package signal

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"testing"
)

// Fixed test-only protobuf values follow MessageProtocol.proto. Build the
// fixture independently of the Go serializer under test.
func pcDistributionFixture() []byte {
	data := []byte{0x33, 0x08, 42, 0x10, 0, 0x1a, 32}
	data = append(data, bytes.Repeat([]byte{1}, 32)...)
	data = append(data, 0x22, 33, 5)
	return append(data, bytes.Repeat([]byte{2}, 32)...)
}

func TestPCGroupDistributionEnvelope(t *testing.T) {
	// Synthetic prefix and placeholder bytes, never encrypted or sent.
	const packet = "AzMBAgM="
	peer := Address{UID: "200", DeviceID: 2}
	distribution := pcDistributionFixture()
	if !ValidPCDistribution(distribution) {
		t.Fatal("rejected distribution fixture")
	}
	init, err := BuildPCGroupInit("g9007199254740993", peer, PCGroupCreate, nil, packet)
	if err != nil {
		t.Fatal(err)
	}
	wire, err := json.Marshal(init)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Kind    *int   `json:"type"`
		Peer    string `json:"uidTo"`
		Group   string `json:"tId"`
		Devices []struct {
			ID     uint32          `json:"deviceId"`
			Cipher string          `json:"data"`
			Time   json.RawMessage `json:"ts"`
		} `json:"data"`
	}
	if json.Unmarshal(wire, &got) != nil || got.Kind == nil || *got.Kind != 0 || got.Peer != peer.UID ||
		got.Group != "9007199254740993" || len(got.Devices) != 1 || got.Devices[0].ID != 2 || got.Devices[0].Time != nil {
		t.Fatal("unexpected command 561 payload")
	}
	if got.Devices[0].Cipher != packet {
		t.Fatal("changed ciphertext")
	}
	var zero int64
	reply, err := BuildPCGroupInit("9007199254740993", peer, PCGroupResponse, &zero, "ATMBAgM=")
	if err != nil {
		t.Fatal(err)
	}
	wire, err = json.Marshal(reply)
	if err != nil || !bytes.Contains(wire, []byte(`"ts":0`)) {
		t.Fatal("lost an explicit timestamp of zero")
	}
	for _, bad := range []string{"", "?", "Aw==", "BDMBAgM=", "AzIBAgM="} {
		if _, err := BuildPCGroupInit("g42", peer, PCGroupCreate, nil, bad); !errors.Is(err, ErrInvalidMessage) {
			t.Errorf("bad packet accepted %q", bad)
		}
	}
	for _, malformed := range [][]byte{nil, {0x33}, distribution[:len(distribution)-1], append([]byte{3, 'g', '4', '2'}, distribution...)} {
		if ValidPCDistribution(malformed) {
			t.Error("malformed distribution accepted")
		}
	}
}

func TestPCGroupMessageFraming(t *testing.T) {
	// 04 || 33 || protobuf(id=42, iteration=0, ciphertext=00..0f) ||
	// 64 placeholder bytes. This tests framing only, never signature validity.
	const packet = "BDMIKhAAGhAAAQIDBAUGBwgJCgsMDQ4PAAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8gISIjJCUmJygpKissLS4vMDEyMzQ1Njc4OTo7PD0+Pw=="
	want := []byte{0x33, 8, 42, 16, 0, 26, 16}
	for i := range 16 {
		want = append(want, byte(i))
	}
	for i := range 64 {
		want = append(want, byte(i))
	}
	got, err := DecodePCGroupMessage(packet)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("wrong type-4 decode: %v", err)
	}
	encoded, err := EncodePCGroupMessage(want)
	if err != nil || encoded != packet {
		t.Fatalf("wrong type-4 encoding: %v", err)
	}
	wrongType := base64.StdEncoding.EncodeToString(append([]byte{3}, want...))
	wrongVersion := base64.StdEncoding.EncodeToString(append([]byte{4, 0x32}, want[1:]...))
	for _, bad := range []string{"", "?", "BA==", wrongType, wrongVersion, packet[:len(packet)-4]} {
		if _, err := DecodePCGroupMessage(bad); !errors.Is(err, ErrInvalidMessage) {
			t.Errorf("bad packet accepted: %v", err)
		}
	}
	if _, err := EncodePCGroupMessage(want[:len(want)-1]); !errors.Is(err, ErrInvalidMessage) {
		t.Error("missing signature byte accepted")
	}
}
