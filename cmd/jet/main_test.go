package main

import (
	"os"
	"testing"

	"github.com/rogpeppe/go-internal/testscript"
)

// TestMain lets scripts run jet as a command without building it first.
func TestMain(m *testing.M) {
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
	})
}
