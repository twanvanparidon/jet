---
id: 12
title: Style message prefixes
kind: feature
status: open
created: 2026-11-28
labels: [runner]
---

## Problem
Tasks call `gum log` and `gum style` to report state, which makes gum a Taskfile dependency.

## Proposal
Lines starting with `info:`, `warn:`, `error:` or `done:` are lifted out of the window and styled as in [reference/output.md](../reference/output.md) ([ADR 0004](../adr/0004-plain-text-messages-styled-by-jet.md)). Whether `error:` stays depends on [issue 16](0016-decide-whether-to-keep-the-error-prefix.md).

## Done when
- [ ] Each prefix gets its style and stays on screen after the window collapses.
- [ ] Under plain `task` the lines print as written.

## Comments

### 2026-11-28, Claude
The markers changed: [ADR 0018](../adr/0018-github-style-message-markers.md) replaces `info:`, `warn:`, `error:` and `done:` with `::notice::`, `::warning::`, `::error::` and `::done::`, decided in [issue 16](0016-decide-whether-to-keep-the-error-prefix.md). The proposal and checklist above now mean those markers.
