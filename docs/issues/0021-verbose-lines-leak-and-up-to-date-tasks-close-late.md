---
id: 21
title: Verbose lines leak and up-to-date tasks close late
kind: bug
status: done
created: 2026-11-28
labels: [runner]
---

## What happened
Running `jet cluster:init` in the k8s template printed lines plain `task` never shows:

```
task: status command test -f "/Users/twan/.config/sops/age/keys.txt" exited zero
task: Task "sops:init" is up to date
```

and `✓ Create the age key used to encrypt secrets, if there is none yet. (4s)` appeared last, after `cluster:init` had finished, with a wrong time.

## Expected
Only what plain `task` would show, plus the windows; an up-to-date task closes in order.

## Steps to reproduce
1. Run `jet cluster:init` with an existing age key.
2. The status line shows, and `sops:init` closes at the very end.

## Comments

### 2026-11-28, Claude
Cause: jet runs task with `--verbose` for its events, which also prints status checks, dynamic variables and more; and an up-to-date task never prints `finished`, so its window stayed open until the run ended.

Fix in the [parser](../../internal/stream/stream.go): `task: Task "x" is up to date` is a new `UpToDate` event, which the [renderer](../../internal/window/window.go) closes at once as `✓ title (up to date)`; every other line go-task prints only with `--verbose` (taken from its `VerboseErrf` and `VerboseOutf` calls) is dropped. New recordings `uptodate` and `skipping` cover it; the wording is the same in task 3.48 and 3.50. Checked in the k8s template with `jet sops:secret`.

### 2026-11-28, Claude
Done in 36faf92, merged into `main`.
