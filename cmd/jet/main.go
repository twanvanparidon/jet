// Command jet runs Taskfiles with a picker and live output windows.
package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"github.com/twanvanparidon/jet/internal/cli"
)

// version is set at build time with -ldflags "-X main.version=<v>".
var version = "dev"

func main() {
	inv := cli.Parse(os.Args[1:])
	switch inv.Mode {
	case cli.ModeVersion:
		fmt.Println("jet", currentVersion())
	default:
		fmt.Fprintln(os.Stderr, "jet: not implemented yet")
		os.Exit(1)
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
