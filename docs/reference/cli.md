# CLI reference

## Commands

| Command | Does |
| --- | --- |
| `jet` | Open the picker; without a terminal, run `task`'s default task instead. |
| `jet <task>... [flags] [VAR=value]...` | Run tasks; same arguments as `task`. |
| `jet -- <task>` | Run a task whose name clashes with a jet command. |
| `jet init` | Write a minimal root `Taskfile.yml`: an empty `includes` block and a `default` task, without a `desc`, that runs `task --list`. |
| `jet add <category>` | Write `.taskfiles/<category>.yml` and add it to the root `includes` with `dir: .`. Names use letters, digits, `-` and `_`. |

## Flags

All `task` flags pass to `task` unchanged (`--watch`, `--dry`, `--force`, `--yes`, `--list`, ...). jet adds:

| Flag | Does |
| --- | --- |
| `--plain` | Disable the output window and styling. |
| `--all` | Show tasks without a `desc` in the picker. |
| `--version` | Print jet's version. |

## Parsing

jet takes out only its own flags and commands; everything else goes to `task` in the original order.

- jet's flags count anywhere before the first `--`.
- `init` and `add` are jet commands only as the first argument after jet's flags: `jet build init` runs the tasks `build` and `init`.
- A leading `--` only marks the rest as task arguments: `jet -- init` runs a task named `init`.
- Any other `--` and everything after it go to `task` unchanged, as its `CLI_ARGS`: `jet build -- --plain` passes `--plain` to the `build` task.
- Without arguments left for `task`, jet opens the picker: `jet --all`.

## Terminal

- When stdin and stdout are terminals, jet runs `task --interactive --output prefixed --verbose <args>` in a pseudo-terminal ([ADR 0013](../adr/0013-run-task-in-a-pseudo-terminal.md)), so `prompt:` confirmations, missing `requires` vars and `interactive: true` commands work.
- jet's terminal is in raw mode while task runs: every key, Ctrl+C included, goes to task, and size changes follow.
- Without a terminal, or with `--plain`, jet runs `task <args>` directly.

## Picker

- Shows tasks with a `desc`; `--all` shows every task `task --list-all` lists.
- Typing filters by task name first, then by name and `desc`; Up and Down (or Tab, Ctrl+P, Ctrl+N) move; Enter runs the task.
- With at least `picker.steps_from` categories ([config](config.md)), the first step lists categories (`k3d ›  3 tasks`), then tasks without a colon. Enter on a category steps into it.
- Typing in the first step searches categories and every task, so `k3d:st` finds `k3d:start` without stepping in.
- Inside a category, Esc, or Backspace on an empty filter, goes back to the first step.
- Categories without a visible task are left out.
- Esc in the first step, or Ctrl+C anywhere, runs nothing and exits `0`.
- The menu draws on stderr, so stdout carries only task output, and is erased when it closes. Rows longer than the terminal are cut with `…`.
- It needs a terminal on stdin and stderr; otherwise jet runs `task` without arguments.

## Task versions

jet is tested with go-task 3.45 and newer; `task test:versions` runs the suite against each version in the range.

| Version | What works |
| --- | --- |
| 3.48 and newer | everything |
| 3.45 to 3.47 | everything except windows: in a terminal jet runs in plain mode, so task's own prompts still work |
| older than 3.45 | running tasks by name; the picker stops with a message, since these versions have no `--nested` listing |

Why 3.48 for windows: `--interactive` arrived in 3.48; `--output prefixed` and `--verbose` are older ([ADR 0020](../adr/0020-pass-task-settings-as-flags.md)). The `task: "x" failed` line arrived in 3.53; before that, jet reads the exit code from task's `Failed to run task` line.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Success, or the picker was cancelled. |
| `130` | Interrupted with Ctrl+C. |
| `127` | `task` is not on `PATH`; jet prints an install hint. |
| `2` | Wrong arguments to `jet init` or `jet add`. |
| other | Passed through from `task`. |
