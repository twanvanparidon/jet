---
id: 16
title: Decide whether to keep the `error:` prefix
kind: task
status: done
created: 2026-11-28
labels: [runner]
---

## What
`error:` clashes with output from tools like kubectl, which print `error: ...` themselves ([ADR 0004](../adr/0004-plain-text-messages-styled-by-jet.md)). Decide to keep it, drop it or replace it.

## Done when
- [x] The decision is recorded; a change supersedes [ADR 0004](../adr/0004-plain-text-messages-styled-by-jet.md).
- [x] [reference/output.md](../reference/output.md) matches the decision.

## Comments

### 2026-11-28, Claude
Another input for the decision: prefixes ending in `:` force YAML quoting. `- echo "info: done"` is a map, not a command, so it has to be written `- 'echo "info: done"'`. A prefix without `: ` (for example `info ` or `::info::`) would avoid that for every message line. Found while recording streams for [issue 10](0010-parse-task-events-from-the-output-stream.md).

### 2026-11-28, Claude
Decided with the maintainer: GitHub-style markers, `::notice::`, `::warning::`, `::error::` and jet's `::done::`, recorded in [ADR 0018](../adr/0018-github-style-message-markers.md), which supersedes ADR 0004. They need no YAML quoting (checked with go-task 3.53.1, a URL in the message included) and don't clash with tool output. [reference/output.md](../reference/output.md#messages) is updated; [issue 12](0012-style-message-prefixes.md) implements them.

### 2026-11-28, Claude
Done in f257d5d, merged into `main`.
