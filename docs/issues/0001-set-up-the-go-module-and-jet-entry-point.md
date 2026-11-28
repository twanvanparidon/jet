---
id: 1
title: Set up the Go module and `jet` entry point
kind: task
status: done
created: 2026-11-28
labels: [cli]
---

## What
Create the Go module and a `cmd/jet` entry point that builds a `jet` binary and prints its version. Everything else builds on this; see the [CLI component](../components/cli.md).

## Why
Pick the flag parser now: it must leave unknown flags alone so they reach `task` ([ADR 0002](../adr/0002-drop-in-replacement-for-task-cli.md)).

## Done when
- [x] `go build ./cmd/jet` produces `jet`.
- [x] `jet --version` prints the version.
- [x] The chosen flag parser passes unknown flags through untouched.

## Comments

### 2026-11-28, Claude
Chose a hand-written parser over cobra or kong: jet only owns `--plain`, `--all`, `--version`, `init`, `add` and a leading `--`, so a framework would mostly be disabled. The rules are in [`Parse`](../../internal/cli/args.go) with table tests in [args_test.go](../../internal/cli/args_test.go), and written down in [reference/cli.md](../reference/cli.md). The entry point is [cmd/jet](../../cmd/jet/main.go); any mode other than `--version` exits `1` with "not implemented yet" until [issue 4](0004-pass-arguments-through-to-task.md).

### 2026-11-28, Claude
Done in 117b35f, merged into `main`.
