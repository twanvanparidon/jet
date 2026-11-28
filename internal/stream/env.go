package stream

import "strings"

// envVars are what jet sets on the task process while it draws windows;
// see docs/reference/environment.md. Nested task calls inherit them, which
// is what gives them their own events (ADR 0015).
var envVars = []string{
	"TASK_OUTPUT=prefixed",
	"TASK_VERBOSE=true",
	"FORCE_COLOR=1",
	"CLICOLOR_FORCE=1",
	"JET=1",
}

// Env returns base with jet's window-mode variables set, replacing any
// values the user had for them.
func Env(base []string) []string {
	out := make([]string, 0, len(base)+len(envVars))
	for _, kv := range base {
		if !overridden(kv) {
			out = append(out, kv)
		}
	}
	return append(out, envVars...)
}

func overridden(kv string) bool {
	name, _, _ := strings.Cut(kv, "=")
	for _, v := range envVars {
		if n, _, _ := strings.Cut(v, "="); n == name {
			return true
		}
	}
	return false
}
