---
id: 9
title: Run `task` in a pseudo-terminal
kind: feature
status: done
created: 2026-11-28
labels: [runner]
---

## Problem
jet reads `task`'s output, but with stdout on a pipe go-task refuses `prompt:`, stops asking for vars and gives `interactive: true` commands no terminal ([ADR 0013](../adr/0013-run-task-in-a-pseudo-terminal.md)).

## Proposal
Start `task` in a pseudo-terminal (`creack/pty`) with `--interactive`, and forward keystrokes, terminal size and signals. See the [runner component](../components/runner.md).

## Done when
- [x] A `prompt:` confirmation works and its answer is respected.
- [x] A missing `requires` var is asked for.
- [x] An `interactive: true` command gets a terminal.
- [x] Ctrl+C stops the run and jet exits `130`.
- [x] Resizing the terminal reaches the running command.

## Comments

### 2026-11-28, Claude
[`taskbin.RunTerminal`](../../internal/taskbin/terminal.go) starts `task --interactive` in a pseudo-terminal with `creack/pty`, puts jet's terminal in raw mode, forwards keys and `SIGWINCH`, and copies output through. A Ctrl+C byte that ends the run gives `130`. [main.go](../../cmd/jet/main.go) uses it when stdin and stdout are terminals and `--plain` is not set; output is still copied as is until [issue 10](0010-parse-task-events-from-the-output-stream.md).

The `pty` script command from [issue 2](0002-set-up-the-test-suite.md) is [pty_test.go](../../cmd/jet/pty_test.go); it sets a window size, since Bubble Tea draws nothing at 0x0. Scripts:
- [terminal.txtar](../../cmd/jet/testdata/script/terminal.txtar): every box above, plus a control showing the same prompt fails without a terminal.
- [picker_terminal.txtar](../../cmd/jet/testdata/script/picker_terminal.txtar): the picker checks from issues [6](0006-pick-a-task-from-a-fuzzy-menu.md) and [8](0008-step-the-picker-by-category.md) and a broken config, which were manual before.

Answering "n" to a `prompt:` makes go-task exit `201`; jet passes that through.

### 2026-11-28, Claude
Done in 740ac63, merged into `main`.
