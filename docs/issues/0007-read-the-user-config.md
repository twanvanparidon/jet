---
id: 7
title: Read the user config
kind: feature
status: open
created: 2026-11-28
labels: [config]
---

## Problem
The picker's step threshold is personal and needs a place to live.

## Proposal
Read the optional `~/.jet/config.yaml` with `picker.steps_from` (default `5`), as in [ADR 0005](../adr/0005-optional-user-config.md) and [reference/config.md](../reference/config.md). See the [config component](../components/config.md).

## Done when
- [ ] No file means defaults, without a warning.
- [ ] `picker.steps_from` is read.
- [ ] Invalid YAML fails with the file path and line.
- [ ] Unit tests cover all three.

## Comments
