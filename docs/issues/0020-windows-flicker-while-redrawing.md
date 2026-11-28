---
id: 20
title: Windows flicker while redrawing
kind: bug
status: done
created: 2026-11-28
labels: [runner]
---

## What happened
While `jet cluster:init` runs, the live windows flash slightly between dim and bright.

## Expected
The windows update without flashing.

## Steps to reproduce
1. Run `jet cluster:init` in the k8s template.
2. Watch the running windows; they flash on every spinner step.

## Comments

### 2026-11-28, Claude
Cause: every 100ms the [renderer](../../internal/window/window.go) moved up, erased the whole live area, then wrote it again, in several writes; the terminal showed the erased state in between.

Fix: each update is collected and written in one piece inside synchronized output marks (`\x1b[?2026h` ... `\x1b[?2026l`), which terminals that support them draw at once. Redraws overwrite each line in place and clear only its end (`\x1b[K`) and the rows a taller frame left; an unchanged frame is not written. `TestRedrawInPlace` in [window_test.go](../../internal/window/window_test.go) checks all three.

### 2026-11-28, Claude
Done in 43aa00a, merged into `main`.
