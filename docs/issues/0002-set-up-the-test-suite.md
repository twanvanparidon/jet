---
id: 2
title: Set up the test suite
kind: task
status: done
created: 2026-11-28
labels: [test]
---

## What
Set up the tests that hold jet to its spec, as decided in [ADR 0017](../adr/0017-test-with-go-tests-and-testscript.md): unit tests with table cases and golden files, and `testscript` scripts in `testdata/script/` that run the `jet` binary against fixture Taskfiles.

## Why
The reference docs (for example [reference/cli.md](../reference/cli.md) and [reference/output.md](../reference/output.md)) are the spec. Every rule there gets a test, so a regression fails `go test ./...`.

## Done when
- [x] `go test ./...` runs unit tests and scripts.
- [x] One passing script runs `jet` against a fixture Taskfile.
- [x] Golden files update with `UPDATE_GOLDEN=1 go test ./...`.
- [x] Checked how scripts get a pseudo-terminal, needed for [issue 9](0009-run-task-in-a-pseudo-terminal.md), [10](0010-parse-task-events-from-the-output-stream.md) and [11](0011-show-a-live-window-per-task.md).
- [x] Documented that every feature issue adds scripts for the reference rules it implements.

## Comments

### 2026-11-28, Claude
Scripts live in [cmd/jet/testdata/script](../../cmd/jet/testdata/script/version.txtar) and run through [main_test.go](../../cmd/jet/main_test.go), which registers `jet` as an in-process command, so no build step is needed. Golden files use [internal/golden](../../internal/golden/golden.go).

Two changes to the plan:
- Golden files update with `UPDATE_GOLDEN=1` instead of `-update`: `go test ./... -update` fails in every package that doesn't define the flag.
- Pseudo-terminal: `testscript`'s `ttyin` attaches a controlling terminal but leaves stdout a pipe, so jet would still see no terminal. [Issue 9](0009-run-task-in-a-pseudo-terminal.md) adds a small custom script command that runs `jet` fully inside a pseudo-terminal and captures the screen.

The rules for adding tests are in the [README](../../README.md#development).

### 2026-11-28, Claude
Done in 6537043, merged into `main`.
