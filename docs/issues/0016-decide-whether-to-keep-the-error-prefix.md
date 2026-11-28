---
id: 16
title: Decide whether to keep the `error:` prefix
kind: task
status: open
created: 2026-11-28
labels: [runner]
---

## What
`error:` clashes with output from tools like kubectl, which print `error: ...` themselves ([ADR 0004](../adr/0004-plain-text-messages-styled-by-jet.md)). Decide to keep it, drop it or replace it.

## Done when
- [ ] The decision is recorded; a change supersedes [ADR 0004](../adr/0004-plain-text-messages-styled-by-jet.md).
- [ ] [reference/output.md](../reference/output.md) matches the decision.

## Comments

### 2026-11-28, Claude
Another input for the decision: prefixes ending in `:` force YAML quoting. `- echo "info: done"` is a map, not a command, so it has to be written `- 'echo "info: done"'`. A prefix without `: ` (for example `info ` or `::info::`) would avoid that for every message line. Found while recording streams for [issue 10](0010-parse-task-events-from-the-output-stream.md).
