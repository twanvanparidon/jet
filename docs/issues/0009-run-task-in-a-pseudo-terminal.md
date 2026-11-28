---
id: 9
title: Run `task` in a pseudo-terminal
kind: feature
status: open
created: 2026-11-28
labels: [runner]
---

## Problem
jet reads `task`'s output, but with stdout on a pipe go-task refuses `prompt:`, stops asking for vars and gives `interactive: true` commands no terminal ([ADR 0013](../adr/0013-run-task-in-a-pseudo-terminal.md)).

## Proposal
Start `task` in a pseudo-terminal (`creack/pty`) with `--interactive`, and forward keystrokes, terminal size and signals. See the [runner component](../components/runner.md).

## Done when
- [ ] A `prompt:` confirmation works and its answer is respected.
- [ ] A missing `requires` var is asked for.
- [ ] An `interactive: true` command gets a terminal.
- [ ] Ctrl+C stops the run and jet exits `130`.
- [ ] Resizing the terminal reaches the running command.

## Comments
