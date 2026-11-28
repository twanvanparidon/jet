---
id: 5
title: Load tasks from the `task` JSON listing
kind: feature
status: open
created: 2026-11-28
labels: [picker]
---

## Problem
The picker needs every task's name, `desc`, `summary` and category.

## Proposal
Run `task --list-all --json --nested --no-status` and parse it into categories and tasks ([ADR 0011](../adr/0011-wrap-the-task-binary.md)). Categories are the first name segment, as in [ADR 0010](../adr/0010-step-the-picker-by-category.md).

## Done when
- [ ] Nested namespaces parse into categories, including root tasks with a colon such as `cluster:init`.
- [ ] `--no-status` is always passed, so no `status:` checks run.
- [ ] Errors from `task` (no Taskfile, invalid YAML) are shown as is.
- [ ] Unit tests use golden JSON from a fixture Taskfile.

## Comments
