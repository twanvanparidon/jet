---
id: 22
title: Picker frames pile up when the menu shrinks
kind: bug
status: done
created: 2026-11-28
labels: [picker]
---

## What happened
Typing in the picker after stepping into a category and back left earlier frames on screen, one per keystroke:

```
> w
❯ flux:watch  Run sync again whenever a manifest changes.
  k3d:stop  Stop the k3d cluster without deleting it.
> wa
> wat
> watch
❯ flux:watch  Run sync again whenever a manifest changes.
  1/24
```

## Expected
Each frame replaces the previous one.

## Steps to reproduce
1. Run `jet` in the k8s template (five categories, so the picker steps).
2. Type `flux`, press Enter, press Esc.
3. Type `watch`.

## Comments

### 2026-11-28, Claude
Cause: Bubble Tea v2.0.8 and its terminal libraries (`x/ansi` 0.11.8, `ultraviolet` from August) misplace an inline frame that gets shorter than the one before. The first shrink here is entering `flux` (10 lines to 8); each later one adds debris. Reproduced 5 out of 5 times in a VT emulator with the template.

Fix: upgrade to Bubble Tea v2.2.0, which brings `x/ansi` 0.12.0 and a newer `ultraviolet`; 0 out of 5. v2.2.0 also erases its own frame on exit, so the workaround from [issue 19](0019-picker-leaves-its-menu-on-screen.md) is removed from [picker.go](../../internal/picker/picker.go): together with the new version it also erased lines printed before jet. Rows stay cut to the terminal width.

Tests:
- [picker_shrink.txtar](../../cmd/jet/testdata/script/picker_shrink.txtar) types fast (the `pty` command got `-delay`), steps in and out, filters and picks, then checks the final screen. It fails with the old dependencies and passes with the new ones.
- A check in [picker_terminal.txtar](../../cmd/jet/testdata/script/picker_terminal.txtar) keeps a line printed before jet on screen; it fails with the old erase put back.

### 2026-11-28, Claude
Done in e43b2f6 and 4f8d9f6, merged into `main`.
