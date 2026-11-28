---
id: 13
title: Run in plain mode without a terminal
kind: feature
status: done
created: 2026-11-28
labels: [runner]
---

## Problem
CI and AI agents run jet without a terminal and need plain, unstyled output.

## Proposal
Without a TTY, with `--plain` or with `JET_PLAIN=1`, jet runs `task` with its output untouched and sets none of its environment variables. See [Plain mode](../reference/output.md) and [reference/environment.md](../reference/environment.md).

## Done when
- [x] Output and exit code match plain `task` byte for byte.
- [x] No `TASK_OUTPUT`, `TASK_VERBOSE` or color variables are set.
- [x] Scripts compare `jet` with `task` for the same Taskfile.

## Comments

### 2026-11-28, Claude
Plain mode already came out of [issue 9](0009-run-task-in-a-pseudo-terminal.md): without a terminal, or with `--plain`, [main.go](../../cmd/jet/main.go) runs `task` directly. This issue adds `JET_PLAIN=1` and [plain.txtar](../../cmd/jet/testdata/script/plain.txtar), which compares jet's stdout and stderr with `task`'s using `cmp`, for a passing and a failing task, and checks that none of jet's variables reach the command, in a pipe and in a terminal with `--plain` or `JET_PLAIN=1`. A control shows window mode does set them. [reference/output.md](../reference/output.md#plain-mode) spells out the rules.

### 2026-11-28, Claude
Done in 3b89e37, merged into `main`.
