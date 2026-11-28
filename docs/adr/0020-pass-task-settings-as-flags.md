---
status: accepted
date: 2026-11-28
---

# Pass task settings as flags, not environment

Supersedes [ADR 0015](0015-nested-windows-for-shell-task-calls.md).

## Context and problem statement

ADR 0015 set `TASK_OUTPUT=prefixed` and `TASK_VERBOSE=true`, plus `FORCE_COLOR` and `CLICOLOR_FORCE`, on the `task` process, so nested `task` calls would get windows of their own. Every command inherits that environment, including commands that capture a nested task's output ([issue 17](../issues/0017-captured-task-output-is-prefixed-under-jet.md)):

```
STATUS=$(task verify --silent)   # [verify] OK:IN_SYNC under jet, OK:IN_SYNC under task
```

so the verify-then-act pattern takes the wrong branch under jet. How does jet get its events without changing what commands see?

## Decision drivers

- Commands behave exactly as under plain `task` ([ADR 0011](0011-wrap-the-task-binary.md): jet never changes run behavior).
- Windows keep working for the task jet starts.

## Considered options

- Pass `--output prefixed --verbose` to the top-level `task` only, and force no colors.
- Keep the environment; Taskfiles that capture task output reset the variables themselves.
- Flags, but keep `FORCE_COLOR` and `CLICOLOR_FORCE` for colored windows.

## Decision outcome

Chosen option: flags only, because a flag reaches the task jet starts and nothing it runs. jet still sets `JET=1`, which changes no tool's output.

### Consequences

- Good, because `$(task x)` inside a Taskfile gives what it gives under plain `task`.
- Good, because windows now work from task 3.48 instead of 3.52: the flags are older than their environment variables.
- Bad, because a `task` call inside a shell command no longer gets a window of its own; its output shows in the calling task's window.
- Bad, because commands inside windows write to a pipe and most tools drop their colors, as with `run.sh`.
- Neutral, because a multi-line command echoed by `--verbose` has only its first line prefixed; the parser drops the rest while the echo's color span is open, and passes it through when colors are off (`NO_COLOR`).
