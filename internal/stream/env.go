package stream

import "strings"

// envVars are what jet sets on the task process while it draws windows;
// see docs/reference/environment.md. Only JET: go-task's own settings go in
// as flags (ADR 0020), because every command inherits the environment and
// a captured `$(task x)` would otherwise come back prefixed.
var envVars = []string{"JET=1"}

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
