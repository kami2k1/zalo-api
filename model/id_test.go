package model_test

import (
	"encoding/json"
	"testing"

	"github.com/kami2k1/zalo-api/model"
)

func TestIDUnmarshalPreservesLargeInteger(t *testing.T) {
	var got struct {
		ID model.ID `json:"id"`
	}
	if err := json.Unmarshal([]byte(`{"id":9223372036854775807}`), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != model.ID("9223372036854775807") {
		t.Fatalf("got %q", got.ID)
	}
	encoded, err := json.Marshal(got.ID)
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != `"9223372036854775807"` {
		t.Fatalf("got JSON %s", encoded)
	}
}

func TestIDUnmarshalPreservesGroupPrefixAndNull(t *testing.T) {
	var id model.ID
	if err := json.Unmarshal([]byte(`"g1234567890123456789"`), &id); err != nil {
		t.Fatal(err)
	}
	if id != model.ID("g1234567890123456789") || id.StripGroupPrefix() != "1234567890123456789" {
		t.Fatalf("unexpected group ID %q", id)
	}
	if err := json.Unmarshal([]byte(`null`), &id); err != nil {
		t.Fatal(err)
	}
	if !id.IsEmpty() {
		t.Fatalf("expected empty ID, got %q", id)
	}
}

func TestAutoDeleteConvJSON(t *testing.T) {
	var got model.AutoDeleteConv
	if err := json.Unmarshal([]byte(`{"threadId":1234567890123456789,"isGroup":1,"ttl":3600}`), &got); err != nil {
		t.Fatal(err)
	}
	if got.ThreadID != model.ID("1234567890123456789") || got.TTL != 3600 {
		t.Fatalf("unexpected auto-delete conversation: %+v", got)
	}
}
