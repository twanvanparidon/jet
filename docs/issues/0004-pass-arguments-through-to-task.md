---
id: 4
title: Pass arguments through to `task`
kind: feature
status: open
created: 2026-11-28
labels: [cli]
---

## Problem
jet should replace `task` on the command line, but nothing runs a task yet.

## Proposal
`jet <args>` runs `task <args>` and exits with its exit code. jet first takes out its own commands (`init`, `add`) and flags (`--plain`, `--all`); `jet -- <task>` runs a task whose name clashes with a jet command. See [ADR 0002](../adr/0002-drop-in-replacement-for-task-cli.md), [ADR 0011](../adr/0011-wrap-the-task-binary.md) and [reference/cli.md](../reference/cli.md).

## Done when
- [ ] Unknown flags and `VAR=value` arguments reach `task` unchanged.
- [ ] The exit code of `task` is jet's exit code.
- [ ] `jet -- init` runs a task named `init`.
- [ ] Scripts cover each case.

## Comments
