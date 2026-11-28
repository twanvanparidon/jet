---
id: 11
title: Show a live window per task
kind: feature
status: done
created: 2026-11-28
labels: [runner]
---

## Problem
`run.sh` gives each step a live window today, and every project repeats it.

## Proposal
Draw a window per task from the parsed events, with the states in [reference/output.md](../reference/output.md): spinner, title, elapsed time and the last `JET_WINDOW_LINES` lines. The title is the `desc`, else the first `summary` line, else the name ([ADR 0012](../adr/0012-window-per-task-from-the-output-stream.md)). Nested tasks nest their windows ([ADR 0015](../adr/0015-nested-windows-for-shell-task-calls.md)).

## Done when
- [x] Success collapses to `✓ <title> (<n>s)`.
- [x] Failure keeps the full output and shows the exit code.
- [x] Parallel `deps` stack their windows.
- [x] Passthrough output pauses the windows until the next task event.

## Comments

### 2026-11-28, Claude
[internal/window](../../internal/window/window.go) is a small renderer of its own rather than Bubble Tea, because Bubble Tea would read stdin and keys must reach task during prompts. It keeps a live area for running windows, redraws it every 100ms and on new output, and prints finished top-level windows for good. [main.go](../../cmd/jet/main.go) wires it to [`stream.Env`](../../internal/stream/env.go), titles from the listing and `JET_WINDOW_LINES`.

Tests:
- [window_test.go](../../internal/window/window_test.go) replays the recorded streams from [issue 10](0010-parse-task-events-from-the-output-stream.md) through a tiny terminal emulator and keeps the final screens as golden files.
- [windows.txtar](../../cmd/jet/testdata/script/windows.txtar) runs real tasks in a pseudo-terminal: live output, summary titles, nesting, parallel deps and a failure box.

Two behaviors worth a look, written down in [reference/output.md](../reference/output.md):
- `deps` are top-level windows, not nested under the task that needs them; the stream has no link between them.
- A task that finishes within one redraw never shows its output, only `✓`. Scripts that checked output in a terminal now check the `✓` line.

### 2026-11-28, Claude
Done in 698c32d, merged into `main`.
