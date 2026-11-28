// Command jet runs Taskfiles with a picker and live output windows.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"

	"golang.org/x/term"

	"github.com/twanvanparidon/jet/internal/cli"
	"github.com/twanvanparidon/jet/internal/config"
	"github.com/twanvanparidon/jet/internal/picker"
	"github.com/twanvanparidon/jet/internal/scaffold"
	"github.com/twanvanparidon/jet/internal/stream"
	"github.com/twanvanparidon/jet/internal/taskbin"
	"github.com/twanvanparidon/jet/internal/tasks"
	"github.com/twanvanparidon/jet/internal/window"
)

// version is set at build time with -ldflags "-X main.version=<v>".
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes one jet invocation and returns its exit code.
func run(args []string, stdout, stderr io.Writer) int {
	inv := cli.Parse(args)
	if os.Getenv("JET_PLAIN") == "1" {
		inv.Plain = true // docs/reference/environment.md
	}
	switch inv.Mode {
	case cli.ModeVersion:
		fmt.Fprintln(stdout, "jet", currentVersion())
		return 0
	case cli.ModeRun:
		return runTask(inv, inv.Args, stdout, stderr)
	case cli.ModePicker:
		return pick(inv, stdout, stderr)
	case cli.ModeInit:
		return initRoot(inv.Args, stdout, stderr)
	case cli.ModeAdd:
		return addCategory(inv.Args, stdout, stderr)
	}
	return 1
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
	if !taskbin.AtLeast(taskbin.Minimum) {
		v, _ := taskbin.Installed()
		fmt.Fprintf(stderr, "jet: the picker needs task %s or newer; this is %s. Run a task by name, or update task.\n", taskbin.Format(taskbin.Minimum), taskbin.Format(v))
		return 1
	}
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
	name, err := picker.Pick(picker.FromListing(listing, inv.All), cfg.Picker.StepsFrom, os.Stdin, os.Stderr)
	if errors.Is(err, picker.ErrCancelled) {
		return 0
	}
	if err != nil {
		fmt.Fprintln(stderr, "jet:", err)
		return 1
	}
	return runTask(inv, []string{name}, stdout, stderr)
}

// runTask runs task with args. In a terminal, task runs in a
// pseudo-terminal so its prompts and interactive commands work while jet
// reads its output (ADR 0013); otherwise, or with --plain, it runs as is.
func runTask(inv cli.Invocation, args []string, stdout, stderr io.Writer) int {
	if inv.Plain || !taskbin.IsTerminal(os.Stdin) || !taskbin.IsTerminal(os.Stdout) || !taskbin.SupportsWindows() {
		return taskbin.Run(args, os.Stdin, stdout, stderr)
	}
	r := window.New(stdout, window.Options{
		Lines:  windowLines(),
		Titles: titles(),
		Width: func() int {
			w, _, err := term.GetSize(int(os.Stdout.Fd()))
			if err != nil {
				return 80
			}
			return w
		},
	})
	r.Start()
	code := taskbin.RunTerminal(args, stream.Env(os.Environ()), os.Stdin, r, stderr)
	r.Finish(code)
	return code
}

// titles maps task names to window titles: the desc, else the first line
// of the summary (ADR 0012). Without a listing, windows use task names.
func titles() map[string]string {
	listing, err := tasks.Load(taskbin.Name, "")
	if err != nil {
		return nil
	}
	out := map[string]string{}
	for _, t := range listing.All() {
		title := t.Desc
		if title == "" {
			title, _, _ = strings.Cut(strings.TrimSpace(t.Summary), "\n")
		}
		if title != "" {
			out[t.Name] = title
		}
	}
	return out
}

// windowLines reads JET_WINDOW_LINES; see docs/reference/environment.md.
func windowLines() int {
	n, err := strconv.Atoi(os.Getenv("JET_WINDOW_LINES"))
	if err != nil || n <= 0 {
		return 10
	}
	return n
}

// initRoot runs `jet init`; see docs/components/scaffold.md.
func initRoot(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		fmt.Fprintln(stderr, "usage: jet init")
		return 2
	}
	path, err := scaffold.Init(".")
	if err != nil {
		fmt.Fprintln(stderr, "jet init:", err)
		return 1
	}
	fmt.Fprintf(stdout, "Created %s\n", filepath.Base(path))
	return 0
}

// addCategory runs `jet add <category>`.
func addCategory(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "usage: jet add <category>")
		return 2
	}
	file, root, err := scaffold.Add(".", args[0])
	if err != nil {
		fmt.Fprintln(stderr, "jet add:", err)
		return 1
	}
	fmt.Fprintf(stdout, "Created %s and included it in %s as %s\n", file, filepath.Base(root), args[0])
	return 0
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
