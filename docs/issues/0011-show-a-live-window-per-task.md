---
id: 11
title: Show a live window per task
kind: feature
status: open
created: 2026-11-28
labels: [runner]
---

## Problem
`run.sh` gives each step a live window today, and every project repeats it.

## Proposal
Draw a window per task from the parsed events, with the states in [reference/output.md](../reference/output.md): spinner, title, elapsed time and the last `JET_WINDOW_LINES` lines. The title is the `desc`, else the first `summary` line, else the name ([ADR 0012](../adr/0012-window-per-task-from-the-output-stream.md)). Nested tasks nest their windows ([ADR 0015](../adr/0015-nested-windows-for-shell-task-calls.md)).

## Done when
- [ ] Success collapses to `✓ <title> (<n>s)`.
- [ ] Failure keeps the full output and shows the exit code.
- [ ] Parallel `deps` stack their windows.
- [ ] Passthrough output pauses the windows until the next task event.

## Comments
