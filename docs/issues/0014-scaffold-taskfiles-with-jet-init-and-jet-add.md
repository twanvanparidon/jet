---
id: 14
title: Scaffold Taskfiles with `jet init` and `jet add`
kind: feature
status: open
created: 2026-11-28
labels: [scaffold]
---

## Problem
New projects copy their Taskfile layout by hand.

## Proposal
`jet init` writes a minimal root `Taskfile.yml`; `jet add <category>` writes `.taskfiles/<category>.yml` and adds it to the root `includes` with `dir: .` ([ADR 0008](../adr/0008-scaffold-empty-taskfiles.md), [scaffold component](../components/scaffold.md)).

## Done when
- [ ] Neither command overwrites an existing file.
- [ ] `jet add` keeps the comments and order of the root Taskfile.
- [ ] `task --list-all` works right after `jet init` and `jet add`.

## Comments
