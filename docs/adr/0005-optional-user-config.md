---
status: accepted
date: 2026-11-28
---

# Keep config to one optional user file

## Context and problem statement

Some jet behavior is personal taste, such as when the picker switches to steps. Little of jet exists yet, so config should stay as small as possible. Where do settings live?

## Decision drivers

- jet works with no config file at all.
- No setting until a feature needs it.
- What a project shows is already expressed in its Taskfile ([ADR 0006](0006-show-tasks-that-have-a-desc.md)).

## Considered options

- One optional user file, `~/.jet/config.yaml`.
- A user file plus a committed project file, `jet.yml`.
- Four overlapping layers (defaults, user, project, project local) that merge.

## Decision outcome

Chosen option: one user file, because the only setting so far is personal, and the Taskfile already covers the project side.

A missing file or key uses the built-in default.

### Consequences

- Good, because there are no merge rules to learn.
- Good, because projects need no jet-specific file.
- Neutral, because a project `jet.yml` can be added later when a setting truly belongs to the project.
