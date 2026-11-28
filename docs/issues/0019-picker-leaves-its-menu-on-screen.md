---
id: 19
title: Picker leaves its menu on screen
kind: bug
status: done
created: 2026-11-28
labels: [picker]
---

## What happened
After picking a task, the last picker frame stays above the task's output: the whole menu when something was typed, the category header (`cluster  (esc to go back)`) otherwise. Seen running `jet` in the k8s template.

## Expected
The menu is erased when the picker closes; only the task's output stays.

## Steps to reproduce
1. Run `jet` in a project with categories.
2. Type `sync` and press Enter.
3. The menu is still on screen above `✓ Push this repo ...`.

## Comments

### 2026-11-28, Claude
Cause: Bubble Tea v2 keeps the last frame when an inline program exits; it moves below the frame and only erases what follows (`cursedRenderer.close`). Returning an empty view, or quitting a frame later, does not help: the empty frame is never drawn.

Fix in [picker.go](../../internal/picker/picker.go): the model records how many lines its last frame had, and `Pick` moves up that many and erases after the program exits. Rows are cut to the terminal width, so each takes exactly one line and the count holds.

Test: the `pty` script command got a `-screen` flag ([pty_test.go](../../cmd/jet/pty_test.go)) that replays the output through `charmbracelet/x/vt` and prints the final screen. [picker_terminal.txtar](../../cmd/jet/testdata/script/picker_terminal.txtar) checks that nothing of the menu stays after picking, stepping in and cancelling; it fails on the old code.

### 2026-11-28, Claude
Superseded by the fix for [issue 22](0022-picker-frames-pile-up-when-the-menu-shrinks.md): Bubble Tea v2.2.0 erases its frame on exit itself, so jet's own erase is removed; keeping it would also erase lines printed before jet.

### 2026-11-28, Claude
Done in 70b2204, merged into `main`.
