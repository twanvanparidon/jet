// Command jet runs Taskfiles with a picker and live output windows.
package main

import (
	"fmt"
	"io"
	"os"
	"runtime/debug"

	"github.com/twanvanparidon/jet/internal/cli"
	"github.com/twanvanparidon/jet/internal/taskbin"
)

// version is set at build time with -ldflags "-X main.version=<v>".
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes one jet invocation and returns its exit code.
func run(args []string, stdout, stderr io.Writer) int {
	inv := cli.Parse(args)
	switch inv.Mode {
	case cli.ModeVersion:
		fmt.Fprintln(stdout, "jet", currentVersion())
		return 0
	case cli.ModeRun:
		return taskbin.Run(inv.Args, os.Stdin, stdout, stderr)
	default:
		fmt.Fprintln(stderr, "jet: not implemented yet")
		return 1
	}
}

// currentVersion prefers the build-time version, then the module version
// that `go install` records.
func currentVersion() string {
	if version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return version
}
