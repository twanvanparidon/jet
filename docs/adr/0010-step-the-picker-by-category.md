---
status: accepted
date: 2026-11-28
---

# Step the picker by category

## Context and problem statement

A flat list of every task gets hard to read once a project has several categories (`k3d`, `flux`, `sops`, ...). How does the picker stay readable as it grows?

## Considered options

- Stepped: pick a category first, then a task in it (`k3d` then `start`).
- Always flat, with fuzzy filtering only.

## Decision outcome

Chosen option: stepped from a threshold, because small projects keep the fast flat list and large ones get a short list at each step.

A category is the first segment of a task name, as go-task's nested JSON listing groups them: `k3d:start` is in `k3d`, and the root task `cluster:init` is in `cluster`. Tasks without a colon show next to the categories in the first step.

The threshold is personal, so it lives in the user config ([ADR 0005](0005-optional-user-config.md)).

### Consequences

- Good, because each step shows a short list.
- Bad, because reaching a task takes one extra pick; typing to filter still matches full task names in the first step.
