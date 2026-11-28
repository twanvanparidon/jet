package taskbin

import (
	"bytes"
	"strings"
	"testing"
)

// reference/cli.md: without task on PATH, jet says how to install it and exits 127.
func TestRunTaskNotFound(t *testing.T) {
	old := Name
	Name = "jet-test-no-such-task"
	t.Cleanup(func() { Name = old })

	var stderr bytes.Buffer
	code := Run([]string{"build"}, nil, &bytes.Buffer{}, &stderr)
	if code != ExitNotFound {
		t.Errorf("exit code = %d, want %d", code, ExitNotFound)
	}
	if !strings.Contains(stderr.String(), "not found on PATH") {
		t.Errorf("stderr = %q, want an install hint", stderr.String())
	}
}
