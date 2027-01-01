package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFacadeIsCurrent(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	want, err := generate(filepath.Join(root, "client"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, output))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytes.ReplaceAll(got, []byte("\r\n"), []byte("\n")), want) {
		t.Fatal("run go generate . from the module root")
	}
}

func TestFacadePreservesDeclarations(t *testing.T) {
	dir := t.TempDir()
	write := func(name, src string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("service.go", `package client
 import (
  stream "io"
  "context"
  "errors"
 )
 type Value struct{}
 type hidden struct{}
 const ( A, B = 1, 2 )
 var ErrSample = errors.New("sample")
 func (v Value) Method() {}
 func Read(ctx context.Context, a,b int, src ...stream.Reader) (out Value, err error) {panic("")}
 func Reset() {}
 `)
	write("service_test.go", "package client\nfunc TestInternal() {}")
	b, err := generate(dir)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{"type Value = client.Value", "const A = client.A", "const B = client.B", "var ErrSample = client.ErrSample", `stream "io"`, "func Read(ctx context.Context, a, b int, src ...stream.Reader) (out Value, err error)", "return client.Read(ctx, a, b, src...)", "client.Reset()"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in %s", want, s)
		}
	}
	for _, unexpected := range []string{"TestInternal", "hidden", "Method(", `"errors"`, "return client.Reset"} {
		if strings.Contains(s, unexpected) {
			t.Errorf("unexpected %q in %s", unexpected, s)
		}
	}
	write("mutable.go", "package client\nvar Current = 1")
	if _, err := generate(dir); err == nil {
		t.Fatal("silently copied mutable exported state")
	}
}
