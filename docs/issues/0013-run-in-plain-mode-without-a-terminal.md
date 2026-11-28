---
id: 13
title: Run in plain mode without a terminal
kind: feature
status: open
created: 2026-11-28
labels: [runner]
---

## Problem
CI and AI agents run jet without a terminal and need plain, unstyled output.

## Proposal
Without a TTY, with `--plain` or with `JET_PLAIN=1`, jet runs `task` with its output untouched and sets none of its environment variables. See [Plain mode](../reference/output.md) and [reference/environment.md](../reference/environment.md).

## Done when
- [ ] Output and exit code match plain `task` byte for byte.
- [ ] No `TASK_OUTPUT`, `TASK_VERBOSE` or color variables are set.
- [ ] Scripts compare `jet` with `task` for the same Taskfile.

## Comments
