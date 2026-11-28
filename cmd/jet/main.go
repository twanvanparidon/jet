// Command jet runs Taskfiles with a picker and live output windows.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime/debug"

	"golang.org/x/term"

	"github.com/twanvanparidon/jet/internal/cli"
	"github.com/twanvanparidon/jet/internal/config"
	"github.com/twanvanparidon/jet/internal/picker"
	"github.com/twanvanparidon/jet/internal/taskbin"
	"github.com/twanvanparidon/jet/internal/tasks"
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
	case cli.ModePicker:
		return pick(inv, stdout, stderr)
	default:
		fmt.Fprintln(stderr, "jet: not implemented yet")
		return 1
	}
}

// pick opens the picker and runs the chosen task. Without a terminal there
// is nobody to pick, so jet runs task without arguments, as plain task would.
func pick(inv cli.Invocation, stdout, stderr io.Writer) int {
	if !interactive() {
		return taskbin.Run(nil, os.Stdin, stdout, stderr)
	}
	cfg, err := loadConfig()
	if err != nil {
		fmt.Fprintln(stderr, "jet:", err)
		return 1
	}
	_ = cfg // used by the stepped picker (issue 8)
	listing, err := tasks.Load(taskbin.Name, "")
	if err != nil {
		var te *tasks.Error
		if errors.As(err, &te) {
			stderr.Write(te.Stderr)
			return te.ExitCode
		}
		fmt.Fprintln(stderr, "jet:", err)
		return 1
	}
	name, err := picker.Pick(picker.Items(listing, inv.All), os.Stdin, os.Stderr)
	if errors.Is(err, picker.ErrCancelled) {
		return 0
	}
	if err != nil {
		fmt.Fprintln(stderr, "jet:", err)
		return 1
	}
	return taskbin.Run([]string{name}, os.Stdin, stdout, stderr)
}

// loadConfig reads the user config; see docs/reference/config.md.
func loadConfig() (config.Config, error) {
	path, err := config.Path()
	if err != nil {
		return config.Default(), nil
	}
	return config.Load(path)
}

// interactive reports whether a user can see and answer the picker: it
// reads keys from stdin and draws on stderr.
func interactive() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stderr.Fd()))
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
