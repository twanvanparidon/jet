// Package golden compares test output with files in testdata.
//
// Set UPDATE_GOLDEN=1 to write the current output instead of comparing:
//
//	UPDATE_GOLDEN=1 go test ./...
//
// An environment variable, not a -update flag, because go test ./... passes
// flags to every package and fails in those that don't define them.
package golden

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// Update reports whether golden files should be rewritten.
func Update() bool { return os.Getenv("UPDATE_GOLDEN") == "1" }

// Assert fails t when got differs from the golden file at path, relative to
// the test's package directory. With UPDATE_GOLDEN=1 it writes got instead.
func Assert(t testing.TB, path string, got []byte) {
	t.Helper()
	if Update() {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden file: %v (run with UPDATE_GOLDEN=1 to create it)", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("output differs from %s (run with UPDATE_GOLDEN=1 to update)\n got:\n%s\nwant:\n%s", path, got, want)
	}
}
