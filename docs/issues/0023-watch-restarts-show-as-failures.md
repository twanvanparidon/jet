---
id: 23
title: Watch restarts show as failures
kind: bug
status: done
created: 2026-11-28
labels: [runner]
---

## What happened
In `jet flux:watch`, a manifest change during a sync restarts the run, and jet shows it as a failure with the full output in a red box:

```
✗ Run sync again whenever a manifest changes. failed with exit code -1 (4s)
```

go-task's watch lines (`task: task "flux:watch" finished running`) also print after every run.

## Expected
A restart reads as a restart; only real failures are red.

## Steps to reproduce
1. Run `jet flux:watch` in the k8s template.
2. Change a manifest while a sync runs.

## Comments

### 2026-11-28, Claude
Recorded go-task 3.53.1 in each case to find a signal that cannot match anything else:

| Case | Line |
| --- | --- |
| Watch restart | `task: "x" failed: context canceled`, no `Failed to run task` |
| Real failure, in watch mode or not | `task: "x" failed: exit status N`, then `Failed to run task` |
| Ctrl+C outside watch mode | `failed: exit status 130` |
| A failing dep next to a slow one | the slow one finishes; nothing is cancelled |

Fix: the [parser](../../internal/stream/stream.go) turns only the exact `context canceled` into a `Stopped` event; every other error stays `Failed`. The [renderer](../../internal/window/window.go) shows `Stopped` as `↻ title restarted after Ns` once task has said `Started watching for tasks`, and as `⊘ cancelled` otherwise. `Started watching` shows once as `◎ Watching ... for changes`; `finished running` is dropped, since the window already shows the outcome.

Tests: new `watchrestart` and `watchfail` recordings (the recorder touches a watched file mid-run), golden screens, and table tests for every error text above. Checked with the real binary in watch mode.

### 2026-11-28, Claude
Done in dd98f27, merged into `main`.
