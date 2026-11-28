package tasks

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/twanvanparidon/jet/internal/golden"
)

const fixture = "testdata/fixture"

// TestListingJSON checks the installed task's listing for the fixture
// against the parsed golden, so any task version that lists the same tasks
// passes. With UPDATE_GOLDEN=1 it also records the raw JSON that TestParse
// reads, with absolute paths replaced so the file is the same everywhere.
func TestListingJSON(t *testing.T) {
	if _, err := exec.LookPath("task"); err != nil {
		t.Skip("task is not installed")
	}
	out, err := exec.Command("task", append([]string{"--dir", fixture}, Args...)...).Output()
	if err != nil {
		t.Fatal(err)
	}
	if golden.Update() {
		abs, _ := filepath.Abs(fixture)
		golden.Assert(t, "testdata/listing.json", bytes.ReplaceAll(out, []byte(abs), []byte("$FIXTURE")))
	}
	l, err := Parse(out)
	if err != nil {
		t.Fatal(err)
	}
	golden.Assert(t, "testdata/listing.golden", []byte(format(l)))
}

// reference: categories are the first name segment (ADR 0010).
func TestParse(t *testing.T) {
	data, err := os.ReadFile("testdata/listing.json")
	if err != nil {
		t.Fatal(err)
	}
	l, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	golden.Assert(t, "testdata/listing.golden", []byte(format(l)))
}

// --no-status: the fixture's status command would create status-ran.
func TestLoadRunsNoStatusChecks(t *testing.T) {
	if _, err := exec.LookPath("task"); err != nil {
		t.Skip("task is not installed")
	}
	dir := copyFixture(t)
	if _, err := Load("task", dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "status-ran")); err == nil {
		t.Fatal("status check ran while listing")
	}
}

// Errors from task are kept as is, with its exit code.
func TestLoadWithoutTaskfile(t *testing.T) {
	if _, err := exec.LookPath("task"); err != nil {
		t.Skip("task is not installed")
	}
	_, err := Load("task", t.TempDir())
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("err = %v, want *Error", err)
	}
	// The message differs per task version ("No Taskfile found", "file
	// does not exist"); jet shows it as is.
	if e.ExitCode == 0 || strings.TrimSpace(string(e.Stderr)) == "" {
		t.Errorf("got code %d, stderr %q", e.ExitCode, e.Stderr)
	}
}

func TestParseInvalidJSON(t *testing.T) {
	if _, err := Parse([]byte("{")); err == nil {
		t.Fatal("want an error")
	}
}

func format(l Listing) string {
	var b strings.Builder
	line := func(indent string, t Task) {
		fmt.Fprintf(&b, "%s%s desc=%q summary=%q aliases=%v\n", indent, t.Name, t.Desc, t.Summary, t.Aliases)
	}
	b.WriteString("root:\n")
	for _, t := range l.Root {
		line("  ", t)
	}
	for _, c := range l.Categories {
		fmt.Fprintf(&b, "category %s:\n", c.Name)
		for _, t := range c.Tasks {
			line("  ", t)
		}
	}
	return b.String()
}

func copyFixture(t *testing.T) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.Walk(fixture, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(fixture, path)
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

// TestMain drops TASK_ variables from the user's shell, so tests that run
// the real task see its defaults.
func TestMain(m *testing.M) {
	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); strings.HasPrefix(name, "TASK_") {
			os.Unsetenv(name)
		}
	}
	os.Exit(m.Run())
}
