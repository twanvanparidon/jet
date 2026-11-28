---
id: 8
title: Step the picker by category
kind: feature
status: open
created: 2026-11-28
labels: [picker]
---

## Problem
A flat menu gets hard to read once a project has many categories.

## Proposal
With at least `picker.steps_from` categories, the first step shows categories and tasks without a colon; picking a category shows its tasks ([ADR 0010](../adr/0010-step-the-picker-by-category.md)). Typing in the first step still matches full task names.

## Done when
- [ ] Steps start at the configured threshold; `0` never steps.
- [ ] Going back from a category returns to the first step.
- [ ] Typing `k3d:st` in the first step finds `k3d:start`.

## Comments
