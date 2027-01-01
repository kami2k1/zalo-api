package client

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/kami2k1/zalo-api/internal/httpclient"
	"github.com/kami2k1/zalo-api/model"
)

func TestReadSessionSnapshotRejectsUnsupportedVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.json")
	if err := os.WriteFile(path, []byte(`{"version":99}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readSessionSnapshot(path); !errors.Is(err, ErrUnsupportedSessionVersion) {
		t.Fatalf("got %v, want ErrUnsupportedSessionVersion", err)
	}
}

func TestWriteSessionSnapshotRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "session.json")
	want := SessionSnapshot{
		SelfID:     model.ID("1234567890123456789"),
		DecryptKey: "key",
		Cookies:    []httpclient.StoredCookie{{Name: "zpw_sek", Value: "cookie"}},
	}
	if err := writeSessionSnapshot(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := readSessionSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.SelfID != want.SelfID || got.DecryptKey != want.DecryptKey || len(got.Cookies) != 1 || got.Cookies[0].Value != "cookie" {
		t.Fatalf("round trip got %+v", got)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["version"] != float64(sessionSnapshotVersion) {
		t.Fatalf("version = %#v", decoded["version"])
	}
}
