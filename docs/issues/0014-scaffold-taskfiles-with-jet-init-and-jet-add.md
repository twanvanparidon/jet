---
id: 14
title: Scaffold Taskfiles with `jet init` and `jet add`
kind: feature
status: done
created: 2026-11-28
labels: [scaffold]
---

## Problem
New projects copy their Taskfile layout by hand.

## Proposal
`jet init` writes a minimal root `Taskfile.yml`; `jet add <category>` writes `.taskfiles/<category>.yml` and adds it to the root `includes` with `dir: .` ([ADR 0008](../adr/0008-scaffold-empty-taskfiles.md), [scaffold component](../components/scaffold.md)).

## Done when
- [x] Neither command overwrites an existing file.
- [x] `jet add` keeps the comments and order of the root Taskfile.
- [x] `task --list-all` works right after `jet init` and `jet add`.

## Comments

### 2026-11-28, Claude
[internal/scaffold](../../internal/scaffold/scaffold.go) implements both; [main.go](../../cmd/jet/main.go) wires them up.

- `jet add` uses `go.yaml.in/yaml/v3` only to find the `includes` block, then inserts text, because a YAML round trip drops blank lines and rewrites quoting. On a copy of the k8s-template Taskfile it added exactly three lines after the `k8s:lint` include.
- `jet init` also writes a `default` task without a `desc` that runs `task --list`: without any task, `task --list-all` exits `1` with "No tasks available".
- On macOS, `Taskfile.yml` also finds `taskfile.yaml`, so the existing file is named as stored on disk.

Tests: [scaffold_test.go](../../internal/scaffold/scaffold_test.go) covers the text edits, errors, and that `task` accepts the result with `dir: .`; [scaffold.txtar](../../cmd/jet/testdata/script/scaffold.txtar) compares the written files. Exit code `2` for usage errors is now in [reference/cli.md](../reference/cli.md).

### 2026-11-28, Claude
Done in 69f96a1, merged into `main`.
