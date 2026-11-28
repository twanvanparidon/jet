# Runner

The runner starts `task` in a pseudo-terminal with the user's arguments and turns its output stream into a readable display. It replaces `run.sh`. It never changes how tasks run ([ADR 0011](../adr/0011-wrap-the-task-binary.md)).

## Serves

- A live window per task ([ADR 0012](../adr/0012-window-per-task-from-the-output-stream.md)): spinner, title, elapsed time and the last lines of output. On success it collapses to one line; on failure the full output stays.
- Nested windows for `task` calls inside shell commands ([ADR 0015](../adr/0015-nested-windows-for-shell-task-calls.md)).
- Window height from `JET_WINDOW_LINES`.
- Message styling: prefixed lines like `info: ...` are lifted out of the window and styled ([ADR 0004](../adr/0004-plain-text-messages-styled-by-jet.md)).
- Passthrough: prompts and interactive commands get the terminal directly; windows pause until the next task event ([ADR 0013](../adr/0013-run-task-in-a-pseudo-terminal.md)).
- Plain mode: without a TTY, or with `--plain`, `task` runs with its output untouched.
- Interrupts: Ctrl+C reaches `task`; jet clears the windows and reports the cancel.

Prompts, required vars and watch mode are go-task's own; the runner adds `--interactive` so missing vars get asked.

Output rules and symbols: [reference/output.md](../reference/output.md).
