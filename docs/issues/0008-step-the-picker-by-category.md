---
id: 8
title: Step the picker by category
kind: feature
status: done
created: 2026-11-28
labels: [picker]
---

## Problem
A flat menu gets hard to read once a project has many categories.

## Proposal
With at least `picker.steps_from` categories, the first step shows categories and tasks without a colon; picking a category shows its tasks ([ADR 0010](../adr/0010-step-the-picker-by-category.md)). Typing in the first step still matches full task names.

## Done when
- [x] Steps start at the configured threshold; `0` never steps.
- [x] Going back from a category returns to the first step.
- [x] Typing `k3d:st` in the first step finds `k3d:start`.

## Comments

### 2026-11-28, Claude
The [picker model](../../internal/picker/picker.go) now builds a `Menu` of root tasks and category groups and steps when there are at least `picker.steps_from` groups ([config](0007-read-the-user-config.md)). Category rows show their task count; categories with no visible task are left out, so `--all` can add categories that a plain menu hides.

Keys and rows are in [reference/cli.md](../reference/cli.md#picker); [picker_test.go](../../internal/picker/picker_test.go) covers the threshold, the first-step rows, stepping in, going back with Esc and Backspace, and full-name search from the first step. Checked by hand in a pseudo-terminal with `steps_from: 2`.

### 2026-11-28, Claude
Done in 08cd988, merged into `main`.
