package golden

import (
	"path/filepath"
	"testing"
)

func TestAssertWritesThenMatches(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.golden")

	t.Setenv("UPDATE_GOLDEN", "1")
	Assert(t, path, []byte("hello\n"))

	t.Setenv("UPDATE_GOLDEN", "")
	Assert(t, path, []byte("hello\n"))
}

func TestAssertReportsDifference(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.golden")
	t.Setenv("UPDATE_GOLDEN", "1")
	Assert(t, path, []byte("hello\n"))
	t.Setenv("UPDATE_GOLDEN", "")

	ft := &fakeT{TB: t}
	Assert(ft, path, []byte("bye\n"))
	if !ft.failed {
		t.Fatal("Assert did not report a difference")
	}
}

type fakeT struct {
	testing.TB
	failed bool
}

func (f *fakeT) Helper()                        {}
func (f *fakeT) Errorf(string, ...any)          { f.failed = true }
func (f *fakeT) Fatalf(format string, a ...any) { f.failed = true }
