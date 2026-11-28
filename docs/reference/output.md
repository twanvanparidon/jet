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

## Plain mode

Used when stdout is not a TTY, or `--plain` or `JET_PLAIN=1` is set. jet runs `task` with output untouched, as CI and AI agents see it.

Tasks with `interactive: true`, `prompt:` confirmations and var prompts always pass through, without a window.
