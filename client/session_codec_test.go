package client

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Fixture only. The desktop client tests its platform-specific codec separately.
type fixtureCodec struct{ fail bool }

func (c fixtureCodec) Seal(b []byte) ([]byte, error) {
	if c.fail {
		return nil, os.ErrPermission
	}
	out := bytes.Clone(b)
	for i := range out {
		out[i] ^= 0xff
	}
	return out, nil
}
func (c fixtureCodec) Open(b []byte) ([]byte, error) { return c.Seal(b) }

func TestProtectedSessionRestoreAndWriteFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile", "cookies.json")
	cfg := Config{SessionFile: path, SessionCodec: fixtureCodec{}}
	c, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err = c.jar.SetAppCookie("fixture-session"); err != nil {
		t.Fatal(err)
	}
	if err = c.setAuthenticated("1234", serviceTestSessionKey); err != nil {
		t.Fatal(err)
	}
	if err = c.persistSession(); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil || len(before) == 0 || bytes.Contains(before, []byte("fixture-session")) {
		t.Fatal("codec not applied")
	}
	restored, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	if !restored.isAuthenticated() || restored.SelfID() != "1234" || restored.Session().IMEI != c.Session().IMEI {
		t.Fatal("protected session did not restore")
	}
	broken := fixtureCodec{true}
	if err := saveSessionFile(path, SessionSnapshot{}, broken); !errors.Is(err, os.ErrPermission) {
		t.Fatal("missing codec error")
	}
	cfg.SessionCodec = broken
	if _, err := NewClient(cfg); !errors.Is(err, os.ErrPermission) {
		t.Fatal("unexpected fallback after unlock failure")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("previous session overwritten")
	}
}
