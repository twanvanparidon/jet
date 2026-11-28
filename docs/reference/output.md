# Output reference

## Message prefixes

A line from a task's output that starts with one of these is styled and kept on screen:

| Prefix | Style |
| --- | --- |
| `info: ` | info log line |
| `warn: ` | warning, yellow |
| `error: ` | error, red |
| `done: ` | bordered box, bold |

```yaml
cmds:
  - echo "info: Cluster {{.CLUSTER_NAME}} is already running"
  - echo "done: Cluster is ready"
```

Under plain `task` the lines print as written.

## Window states

| State | Shows |
| --- | --- |
| Running | `⠋ <title> (12s)` and the last `JET_WINDOW_LINES` lines, dimmed |
| Success | `✓ <title> (12s)` |
| Failure | full output in a red box, then `✗ <title> failed with exit code <n> (12s)` |
| Cancelled | `⊘ <title> cancelled after 12s` |

There is one window per task. The title is the task's `desc`, else the first line of its `summary`, else its name. Parallel `deps` stack their windows. `task` calls inside shell commands nest their windows under the calling task.

- A finished top-level window is printed for good, with its nested windows indented below it; running windows redraw in place below.
- Output that finishes within one redraw never shows: a fast task goes straight to `✓`.
- `deps` show as their own top-level windows, before the task that needs them: the stream does not say which task asked for a dep.
- go-task's own errors (`task: Failed to run task ...`) print below the windows as they are.

## Plain mode

Used when stdin or stdout is not a terminal, or `--plain` or `JET_PLAIN=1` is set. jet runs `task` directly with output untouched, as CI and AI agents see it: stdout, stderr and exit code match plain `task` byte for byte, and jet sets none of the variables in [environment.md](environment.md). With `--plain` in a terminal, task gets that terminal itself, so its own prompts still work.

Tasks with `interactive: true`, `prompt:` confirmations and var prompts always pass through, without a window.
