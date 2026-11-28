---
id: 10
title: Parse task events from the output stream
kind: feature
status: open
created: 2026-11-28
labels: [runner]
---

## Problem
Windows need to know which task each line belongs to and when each task starts and ends.

## Proposal
Set `TASK_OUTPUT=prefixed` and `TASK_VERBOSE=true` ([reference/environment.md](../reference/environment.md)) and parse the stream into events: started, finished, failed with exit status, output line with its prefix chain, and passthrough ([ADR 0012](../adr/0012-window-per-task-from-the-output-stream.md), [ADR 0015](../adr/0015-nested-windows-for-shell-task-calls.md)).

## Done when
- [ ] Nested chains like `[flux:up] [flux:install] line` resolve to the inner task.
- [ ] Parallel `deps` interleave correctly.
- [ ] Verbose command echo lines (`task: [x] cmd`) are dropped.
- [ ] Unit tests replay recorded streams from golden files.

## Comments
