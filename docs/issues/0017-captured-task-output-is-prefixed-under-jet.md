---
id: 17
title: Captured task output is prefixed under jet
kind: bug
status: done
created: 2026-11-28
labels: [runner]
---

## What happened
In a terminal, jet sets `TASK_OUTPUT=prefixed`, `TASK_VERBOSE=true`, `FORCE_COLOR=1` and `CLICOLOR_FORCE=1` on the `task` process ([ADR 0015](../adr/0015-nested-windows-for-shell-task-calls.md)), and every command inherits them. A command that captures a nested task's output gets the prefix too:

```
STATUS=$(task verify --silent)   # [verify] OK:IN_SYNC, not OK:IN_SYNC
```

so `[ "$STATUS" = "OK:IN_SYNC" ]` takes the wrong branch. Found through `./jet test`: `TestTaskAcceptsTheResult` in [scaffold_test.go](../../internal/scaffold/scaffold_test.go) failed with `k3d:where ran in "[k3d:where] /var/..."`.

## Expected
Commands behave exactly as under plain `task`; only jet's own display changes.

## Steps to reproduce
1. In a terminal, run `jet up` on a Taskfile whose `up` task runs `STATUS=$(task verify --silent)` and compares it.
2. The comparison fails; with plain `task up` it passes.

## Comments

### 2026-11-28, Claude
Fixed by passing go-task's settings as flags to the top-level `task` only ([ADR 0020](../adr/0020-pass-task-settings-as-flags.md), superseding ADR 0015): [`InteractiveArgs`](../../internal/taskbin/terminal.go) now holds `--interactive --output prefixed --verbose`, and [`stream.Env`](../../internal/stream/env.go) sets only `JET=1`. Nested task calls lose their own windows; windows now work from task 3.48.

The regression script [capture.txtar](../../cmd/jet/testdata/script/capture.txtar) uses the verify-then-act pattern. It exposed a second bug: `--verbose` echoes a multi-line command with only its first line prefixed, so the source lines showed as passthrough. The [parser](../../internal/stream/stream.go) now drops them while the echo's color span is open; a new [multiline recording](../../internal/stream/testdata/multiline.events) covers it.

Tests that run the real `task` now drop the user's `TASK_` variables in `TestMain`, so a shell setting can't change their results. `./jet test` passes in a terminal, and `task test:versions` passes on all five versions.

### 2026-11-28, Claude
Done in 2147206, merged into `main`.
