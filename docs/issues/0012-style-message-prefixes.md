---
id: 12
title: Style message prefixes
kind: feature
status: done
created: 2026-11-28
labels: [runner]
---

## Problem
Tasks call `gum log` and `gum style` to report state, which makes gum a Taskfile dependency.

## Proposal
Lines starting with `info:`, `warn:`, `error:` or `done:` are lifted out of the window and styled as in [reference/output.md](../reference/output.md) ([ADR 0004](../adr/0004-plain-text-messages-styled-by-jet.md)). Whether `error:` stays depends on [issue 16](0016-decide-whether-to-keep-the-error-prefix.md).

## Done when
- [x] Each prefix gets its style and stays on screen after the window collapses.
- [x] Under plain `task` the lines print as written.

## Comments

### 2026-11-28, Claude
The markers changed: [ADR 0018](../adr/0018-github-style-message-markers.md) replaces `info:`, `warn:`, `error:` and `done:` with `::notice::`, `::warning::`, `::error::` and `::done::`, decided in [issue 16](0016-decide-whether-to-keep-the-error-prefix.md). The proposal and checklist above now mean those markers.

### 2026-11-28, Claude
The [renderer](../../internal/window/window.go) matches `::notice::`, `::warning::`, `::error::` and `::done::` on output lines, ignores parameters (`::warning title=Age::...`), prints the styled message above the live area and keeps it out of the window and its failure box. Styles are in [reference/output.md](../reference/output.md#messages).

Tests: unit tests in [window_test.go](../../internal/window/window_test.go); the recorded stream fixture now uses `::notice::`, so the replayed [parallel screen](../../internal/window/testdata/parallel.screen) shows a styled message; [messages.txtar](../../cmd/jet/testdata/script/messages.txtar) checks styling in a terminal and raw markers without one.

### 2026-11-28, Claude
Done in 5b3beb4, merged into `main`.
