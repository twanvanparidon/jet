package stream

import (
	"slices"
	"testing"
)

// reference/environment.md: the variables jet sets while drawing windows.
func TestEnv(t *testing.T) {
	got := Env([]string{"PATH=/bin", "TASK_OUTPUT=group", "HOME=/h"})
	want := []string{"PATH=/bin", "HOME=/h", "TASK_OUTPUT=prefixed", "TASK_VERBOSE=true", "FORCE_COLOR=1", "CLICOLOR_FORCE=1", "JET=1"}
	if !slices.Equal(got, want) {
		t.Errorf("Env() = %q\nwant %q", got, want)
	}
}
