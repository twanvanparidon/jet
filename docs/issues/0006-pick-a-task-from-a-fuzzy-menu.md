---
id: 6
title: Pick a task from a fuzzy menu
kind: feature
status: done
created: 2026-11-28
labels: [picker]
---

## Problem
Every project carries its own `default` task with `gum filter` to pick a task.

## Proposal
Bare `jet` opens a fuzzy menu of tasks that have a `desc` ([ADR 0006](../adr/0006-show-tasks-that-have-a-desc.md)); `--all` shows every task. The chosen task runs like `jet <task>`. See the [picker component](../components/picker.md) and [reference/cli.md](../reference/cli.md).

## Done when
- [x] Only tasks with a `desc` show; `--all` shows the rest.
- [x] Each entry shows the name and `desc`.
- [x] Esc runs nothing and exits `0`.
- [x] The chosen task runs with the same output as `jet <task>`.

## Comments

### 2026-11-28, Claude
The menu is [internal/picker](../../internal/picker/picker.go), a Bubble Tea v2 model (same Charm versions go-task 3.53.1 uses) with `sahilm/fuzzy`. [main.go](../../cmd/jet/main.go) loads the listing, shows the menu on stderr and runs the chosen task through the same path as `jet <task>`.

Decisions, now in [reference/cli.md](../reference/cli.md#picker):
- Name matches rank before matches through the `desc`; otherwise `k3dst` picked `k3d:up` because its desc says "start".
- Without a terminal, bare `jet` runs `task`'s default task instead of failing, like plain mode.

Model tests are in [picker_test.go](../../internal/picker/picker_test.go); the no-terminal case is a [script](../../cmd/jet/testdata/script/picker_no_terminal.txtar). The full menu was checked by hand in a pseudo-terminal; it draws nothing at size 0x0, so the terminal command in [issue 9](0009-run-task-in-a-pseudo-terminal.md) must set a window size.

### 2026-11-28, Claude
Done in 5588bf5, merged into `main`.
