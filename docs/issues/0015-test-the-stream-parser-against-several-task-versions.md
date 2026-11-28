---
id: 15
title: Test the stream parser against several `task` versions
kind: task
status: open
created: 2026-11-28
labels: [runner, test]
---

## What
Run the scripts against a range of `task` versions, so a change in its verbose log lines or JSON listing shows up as a failing test ([ADR 0011](../adr/0011-wrap-the-task-binary.md)).

## Done when
- [ ] The supported `task` version range is decided and written in [reference/cli.md](../reference/cli.md).
- [ ] The suite runs once per version in the range.
- [ ] A failure names the `task` version it failed on.

## Comments
