---
id: 7
title: Read the user config
kind: feature
status: done
created: 2026-11-28
labels: [config]
---

## Problem
The picker's step threshold is personal and needs a place to live.

## Proposal
Read the optional `~/.jet/config.yaml` with `picker.steps_from` (default `5`), as in [ADR 0005](../adr/0005-optional-user-config.md) and [reference/config.md](../reference/config.md). See the [config component](../components/config.md).

## Done when
- [x] No file means defaults, without a warning.
- [x] `picker.steps_from` is read.
- [x] Invalid YAML fails with the file path and line.
- [x] Unit tests cover all three.

## Comments

### 2026-11-28, Claude
[internal/config](../../internal/config/config.go) reads `~/.jet/config.yaml` with `go.yaml.in/yaml/v3`, the YAML library go-task uses. [main.go](../../cmd/jet/main.go) loads it only when the picker opens, so `jet <task>` never fails on a broken config.

One addition to the plan: unknown keys and negative values are errors too, naming the file and line, so `steps-from` is caught instead of silently ignored. Written down in [reference/config.md](../reference/config.md); covered by table tests in [config_test.go](../../internal/config/config_test.go).

### 2026-11-28, Claude
Done in 584c588, merged into `main`.
