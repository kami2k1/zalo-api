package signal

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"

	"go.mau.fi/libsignal/kdf"
)

// These are hashes of 64 bytes from Node hkdfSync("sha256", ...), not
// captured keys or complete Signal messages. The same synthetic input and
// salt isolate the effect of changing the HKDF info parameter.
func TestPCKDFDomainSeparation(t *testing.T) {
	for _, v := range []struct{ purpose, pc, library string }{
		{"Text", "99afaf7fe5f183a7855f8dc566a7019ca265fbdb41eff294c41b91df3c1a5ac2", "e12da9b59cf244486e639ec4d85a03b39f2e96ea964ab46cbf0518c9f67cefb0"},
		{"Ratchet", "0c860c66c6eefcd612eef6793ba339d60cc1075983f573a3930d3c3adfdff2ef", "4fe7bb55724c1fe46b9c417d159f75bca10a239ca1f3c4fde03a71d3f681af91"},
		{"MessageKeys", "bb6b1c79601ae9b0859c8cda61f8039b1cf04da925237321c1374a772190d042", "67d0155aa6c5098318b3c937f65f7127b4a83509e4773ef051ca3172c3190a2f"},
		{"Group", "db6e58d0d23c9da34622b8d6d0b9b93e270255c5d93faed50e23d80f3333d899", "1c3d98574840f75296aa25fc7c8a8a3c2b97185df03bc8bf0602bdae05ea4351"},
	} {
		t.Run(v.purpose, func(t *testing.T) {
			derive := func(prefix string) string {
				out, err := kdf.DeriveSecrets(bytes.Repeat([]byte{1}, 32), bytes.Repeat([]byte{2}, 32), []byte(prefix+v.purpose), 64)
				if err != nil {
					t.Fatal(err)
				}
				return fmt.Sprintf("%x", sha256.Sum256(out))
			}
			pc, library := derive("Zalo"), derive("Whisper")
			if pc != v.pc || library != v.library || pc == library {
				t.Fatal("HKDF result differs from the reference vectors")
			}
		})
	}
}
