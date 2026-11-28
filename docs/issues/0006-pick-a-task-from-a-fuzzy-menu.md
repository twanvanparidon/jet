---
id: 6
title: Pick a task from a fuzzy menu
kind: feature
status: open
created: 2026-11-28
labels: [picker]
---

## Problem
Every project carries its own `default` task with `gum filter` to pick a task.

## Proposal
Bare `jet` opens a fuzzy menu of tasks that have a `desc` ([ADR 0006](../adr/0006-show-tasks-that-have-a-desc.md)); `--all` shows every task. The chosen task runs like `jet <task>`. See the [picker component](../components/picker.md) and [reference/cli.md](../reference/cli.md).

## Done when
- [ ] Only tasks with a `desc` show; `--all` shows the rest.
- [ ] Each entry shows the name and `desc`.
- [ ] Esc runs nothing and exits `0`.
- [ ] The chosen task runs with the same output as `jet <task>`.

## Comments
