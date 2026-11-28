package stream

import (
	"slices"
	"testing"
)

// reference/environment.md: jet sets only JET; go-task's settings are flags
// (ADR 0020), and the user's own TASK_ variables stay as they are.
func TestEnv(t *testing.T) {
	got := Env([]string{"PATH=/bin", "TASK_OUTPUT=group", "JET=0", "HOME=/h"})
	want := []string{"PATH=/bin", "TASK_OUTPUT=group", "HOME=/h", "JET=1"}
	if !slices.Equal(got, want) {
		t.Errorf("Env() = %q\nwant %q", got, want)
	}
}
