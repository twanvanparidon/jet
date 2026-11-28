---
status: accepted
date: 2026-11-28
---

# Show a window per task from task's output stream

Supersedes [ADR 0003](0003-live-output-window-for-every-command.md).

## Context and problem statement

ADR 0003 put a live window around every command, which needs hooks inside go-task. With jet wrapping the binary ([ADR 0011](0011-wrap-the-task-binary.md)), jet only sees the output stream. A window per command was also noisy: fast commands like `mkdir` or `echo` each left a line. How does jet draw windows from the stream?

## Considered options

- One window per task, built from `--output prefixed` lines and `--verbose` start, finish and failure lines.
- One window around the whole `task` run, like `run.sh` around a single command.
- Pass output through untouched.

## Decision outcome

Chosen option: one window per task, because it keeps what `run.sh` gave per step while staying readable for tasks with many commands.

- A task's window opens on `started`, collapses to `✓` on `finished` and keeps its full output on `failed`.
- Parallel `deps` get one window each, stacked.
- The title is the task's `desc`, else the first line of its `summary`, else its name. A custom `prefix:` is not used: lines carry the prefix but task events carry the name, so jet could not link them.
- `interactive: true` tasks are not prefixed by go-task, so jet passes them through.
- `task` calls inside shell commands get windows nested under the calling task ([ADR 0015](0015-nested-windows-for-shell-task-calls.md)).

### Consequences

- Good, because Taskfiles drop `RUN` vars and `run.sh`.
- Good, because helper tasks without a `desc` can still get a readable title through `summary`.
- Bad, because titles cannot be templated, so "Creating cluster dev" becomes the plain summary text.
- Bad, because jet overrides a Taskfile's own `output:` setting while it draws windows.
- Neutral, because `--plain` passes output through untouched.
- Neutral, because lines redrawn with `\r`, like progress bars, only show once their line ends.
- Neutral, because the terminal handling is in [ADR 0013](0013-run-task-in-a-pseudo-terminal.md).
