---
id: 4
title: Pass arguments through to `task`
kind: feature
status: done
created: 2026-11-28
labels: [cli]
---

## Problem
jet should replace `task` on the command line, but nothing runs a task yet.

## Proposal
`jet <args>` runs `task <args>` and exits with its exit code. jet first takes out its own commands (`init`, `add`) and flags (`--plain`, `--all`); `jet -- <task>` runs a task whose name clashes with a jet command. See [ADR 0002](../adr/0002-drop-in-replacement-for-task-cli.md), [ADR 0011](../adr/0011-wrap-the-task-binary.md) and [reference/cli.md](../reference/cli.md).

## Done when
- [x] Unknown flags and `VAR=value` arguments reach `task` unchanged.
- [x] The exit code of `task` is jet's exit code.
- [x] `jet -- init` runs a task named `init`.
- [x] Scripts cover each case.

## Comments

### 2026-11-28, Claude
[`taskbin.Run`](../../internal/taskbin/taskbin.go) runs `task` with the streams attached and returns its exit code; [main.go](../../cmd/jet/main.go) calls it for every run. Scripts are in [passthrough.txtar](../../cmd/jet/testdata/script/passthrough.txtar). They compare jet's exit code with `task`'s directly, since go-task returns `201` for a failed command and `200` for an unknown task, not the command's own code (`-x` changes that and passes through too).

Also:
- Ctrl+C reaches `task` through the process group; jet waits and exits `130`. Checked by hand in a pseudo-terminal; an automated test follows with the pseudo-terminal command in [issue 9](0009-run-task-in-a-pseudo-terminal.md).
- Without `task` on `PATH`, jet exits `127` with an install hint, now in [reference/cli.md](../reference/cli.md); covered by a unit test.

### 2026-11-28, Claude
Done in b7d839f, merged into `main`.
