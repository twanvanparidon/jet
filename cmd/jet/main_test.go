package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/rogpeppe/go-internal/testscript"

	"github.com/twanvanparidon/jet/internal/taskbin"
)

// TestMain lets scripts run jet as a command without building it first.
// It also drops TASK_ variables from the user's shell, so scripts see
// task's defaults.
func TestMain(m *testing.M) {
	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); strings.HasPrefix(name, "TASK_") {
			os.Unsetenv(name)
		}
	}
	testscript.Main(m, map[string]func(){
		"jet": func() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) },
	})
}

// TestScript runs the end-to-end scripts in testdata/script. Each script
// checks rules from docs/reference/. Set UPDATE_GOLDEN=1 to rewrite files
// compared with `cmp`.
func TestScript(t *testing.T) {
	testscript.Run(t, testscript.Params{
		Dir:                 "testdata/script",
		RequireExplicitExec: true,
		UpdateScripts:       os.Getenv("UPDATE_GOLDEN") == "1",
		Cmds: map[string]func(*testscript.TestScript, bool, []string){
			"pty": ptyCommand,
		},
		// [task-windows]: the installed task is new enough for windows; older
		// ones fall back to plain mode (reference/cli.md#task-versions).
		Condition: func(cond string) (bool, error) {
			if cond == "task-windows" {
				return taskbin.SupportsWindows(), nil
			}
			return false, fmt.Errorf("unknown condition %q", cond)
		},
	})
}
