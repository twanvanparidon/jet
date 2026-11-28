---
id: 10
title: Parse task events from the output stream
kind: feature
status: done
created: 2026-11-28
labels: [runner]
---

## Problem
Windows need to know which task each line belongs to and when each task starts and ends.

## Proposal
Set `TASK_OUTPUT=prefixed` and `TASK_VERBOSE=true` ([reference/environment.md](../reference/environment.md)) and parse the stream into events: started, finished, failed with exit status, output line with its prefix chain, and passthrough ([ADR 0012](../adr/0012-window-per-task-from-the-output-stream.md), [ADR 0015](../adr/0015-nested-windows-for-shell-task-calls.md)).

## Done when
- [x] Nested chains like `[flux:up] [flux:install] line` resolve to the inner task.
- [x] Parallel `deps` interleave correctly.
- [x] Verbose command echo lines (`task: [x] cmd`) are dropped.
- [x] Unit tests replay recorded streams from golden files.

## Comments

### 2026-11-28, Claude
[`stream.Parser`](../../internal/stream/stream.go) turns the byte stream into `Started`, `Finished`, `Failed` (with exit status), `Command`, `Output`, `Log` and `Passthrough` events, with the prefix chain as `Parents` for nested runs. [`stream.Env`](../../internal/stream/env.go) sets the variables from [reference/environment.md](../reference/environment.md); the [window renderer](0011-show-a-live-window-per-task.md) uses it.

What the real stream looks like, recorded from go-task 3.53.1 in a pseudo-terminal into [testdata](../../internal/stream/testdata/Taskfile.yml):
- Color codes everywhere, and resets that open the next line; matching ignores them, `Text` keeps them.
- Output without a final newline is flushed as its own prefixed line when the command ends.
- Nested runs leave a reset-only `[up] ` line; it is dropped.
- Prompts arrive as an unprefixed partial line, so a partial line that can no longer become a `task:` or `[prefix]` line is passthrough right away.

Command echo lines are not dropped but parsed as `Command` events, so a window can show the command it is running; the renderer decides. `TestParseIgnoresChunking` feeds every recording in 1, 2, 7 and 64 byte chunks; it caught passthrough losing `\r` when a line arrived whole.

Unrelated finding for [issue 16](0016-decide-whether-to-keep-the-error-prefix.md): `- echo "info: up is done"` is invalid YAML (the `: ` makes a map), so every message line needs quoting: `- 'echo "info: up is done"'`.

### 2026-11-28, Claude
Done in 57c3837, merged into `main`.
