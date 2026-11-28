---
id: 15
title: Test the stream parser against several `task` versions
kind: task
status: done
created: 2026-11-28
labels: [runner, test]
---

## What
Run the scripts against a range of `task` versions, so a change in its verbose log lines or JSON listing shows up as a failing test ([ADR 0011](../adr/0011-wrap-the-task-binary.md)).

## Done when
- [x] The supported `task` version range is decided and written in [reference/cli.md](../reference/cli.md).
- [x] The suite runs once per version in the range.
- [x] A failure names the `task` version it failed on.

## Comments

### 2026-11-28, Claude
Decided range, in [reference/cli.md](../reference/cli.md#task-versions): tested from 3.45; windows need 3.52. Found by building releases from source and probing each:
- `--nested` listing: missing in 3.40, present in 3.45. Older versions get a clear message from the picker instead of task's usage text.
- `--interactive` 3.48, `TASK_VERBOSE` from the environment 3.50, `TASK_OUTPUT` from the environment 3.52. Below 3.52 jet uses plain mode in a terminal ([`taskbin.SupportsWindows`](../../internal/taskbin/version.go)).
- The `task: "x" failed` line only exists from 3.53; the [renderer](../../internal/window/window.go) now reads the exit code from `Failed to run task` when it is missing.

`task test:versions` in [Taskfile.yml](../../Taskfile.yml) builds each version with `go install` into `.task/versions/` and runs the suite, naming the version that failed. Scripts that need windows use the `[task-windows]` condition; [windows_fallback.txtar](../../cmd/jet/testdata/script/windows_fallback.txtar) covers plain mode on old versions.

Bug found on the way: the condition was first called `[windows]`, which testscript already defines as `GOOS == windows`, so every window script had been skipping silently on macOS since it was added. Renamed, and checked that the scripts now run.

### 2026-11-28, Claude
Done in b98f8b7, merged into `main`.
