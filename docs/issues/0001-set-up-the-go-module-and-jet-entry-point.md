---
id: 1
title: Set up the Go module and `jet` entry point
kind: task
status: open
created: 2026-11-28
labels: [cli]
---

## What
Create the Go module and a `cmd/jet` entry point that builds a `jet` binary and prints its version. Everything else builds on this; see the [CLI component](../components/cli.md).

## Why
Pick the flag parser now: it must leave unknown flags alone so they reach `task` ([ADR 0002](../adr/0002-drop-in-replacement-for-task-cli.md)).

## Done when
- [ ] `go build ./cmd/jet` produces `jet`.
- [ ] `jet --version` prints the version.
- [ ] The chosen flag parser passes unknown flags through untouched.

## Comments
