---
id: 2
title: Set up the test suite
kind: task
status: open
created: 2026-11-28
labels: [test]
---

## What
Set up the tests that hold jet to its spec, as decided in [ADR 0017](../adr/0017-test-with-go-tests-and-testscript.md): unit tests with table cases and golden files, and `testscript` scripts in `testdata/script/` that run the `jet` binary against fixture Taskfiles.

## Why
The reference docs (for example [reference/cli.md](../reference/cli.md) and [reference/output.md](../reference/output.md)) are the spec. Every rule there gets a test, so a regression fails `go test ./...`.

## Done when
- [ ] `go test ./...` runs unit tests and scripts.
- [ ] One passing script runs `jet` against a fixture Taskfile.
- [ ] Golden files update with `go test ./... -update`.
- [ ] Checked how scripts get a pseudo-terminal, needed for [issue 9](0009-run-task-in-a-pseudo-terminal.md), [10](0010-parse-task-events-from-the-output-stream.md) and [11](0011-show-a-live-window-per-task.md).
- [ ] Documented that every feature issue adds scripts for the reference rules it implements.

## Comments
