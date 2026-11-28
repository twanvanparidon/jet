// Package cli turns jet's command line into an Invocation.
//
// jet takes out only its own flags and commands; every other argument is left
// for task, in order and unchanged. See docs/reference/cli.md.
package cli

// Mode is what a jet invocation does.
type Mode int

const (
	// ModePicker opens the task picker: no arguments left for task.
	ModePicker Mode = iota
	// ModeRun runs task with Args.
	ModeRun
	// ModeInit runs `jet init` with Args.
	ModeInit
	// ModeAdd runs `jet add` with Args.
	ModeAdd
	// ModeVersion prints jet's version.
	ModeVersion
)

// Invocation is a parsed jet command line.
type Invocation struct {
	Mode  Mode
	Plain bool // --plain: no windows, no styling.
	All   bool // --all: show tasks without a desc in the picker.
	// Args are the arguments for task (ModeRun) or for the jet command
	// (ModeInit, ModeAdd), in their original order.
	Args []string
}

// Parse reads jet's own flags from args (without the program name) and
// leaves the rest for task.
//
// Rules:
//   - --plain, --all and --version are jet's, anywhere before the first "--".
//   - "--" and everything after it belong to task (its CLI_ARGS), except when
//     "--" is the first argument left: then it only marks the rest as task
//     arguments, so `jet -- init` runs a task named init.
//   - init and add are jet commands only as the first argument left.
func Parse(args []string) Invocation {
	var inv Invocation
	rest := make([]string, 0, len(args))
	for i, arg := range args {
		if arg == "--" {
			rest = append(rest, args[i:]...)
			break
		}
		switch arg {
		case "--plain":
			inv.Plain = true
		case "--all":
			inv.All = true
		case "--version":
			inv.Mode = ModeVersion
		default:
			rest = append(rest, arg)
		}
	}

	if inv.Mode == ModeVersion {
		return inv
	}
	switch {
	case len(rest) == 0:
		inv.Mode = ModePicker
	case rest[0] == "--":
		inv.Mode = ModeRun
		inv.Args = rest[1:]
	case rest[0] == "init":
		inv.Mode = ModeInit
		inv.Args = rest[1:]
	case rest[0] == "add":
		inv.Mode = ModeAdd
		inv.Args = rest[1:]
	default:
		inv.Mode = ModeRun
		inv.Args = rest
	}
	return inv
}
