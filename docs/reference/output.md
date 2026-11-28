# Output reference

## Messages

A line from a task's output that starts with one of these markers is styled and kept on screen ([ADR 0018](../adr/0018-github-style-message-markers.md)):

| Marker | Style |
| --- | --- |
| `::notice::` | info line, `•` |
| `::warning::` | warning, yellow `!` |
| `::error::` | error, red `✗` |
| `::done::` | bordered box, bold |

```yaml
cmds:
  - echo ::notice::Cluster {{.CLUSTER_NAME}} is already running
  - echo ::done::Cluster is ready
```

- No YAML quoting needed: `::` is followed by a letter, not a space.
- Parameters after the name are ignored, as in GitHub Actions: `::notice title=Flux::In sync`.
- A message is lifted out of its window and stays on screen after the window collapses.
- Under plain `task` the lines print as written; in GitHub Actions the first three become annotations.

## Window states

| State | Shows |
| --- | --- |
| Running | `⠋ <title> (12s)` and the last `JET_WINDOW_LINES` lines, dimmed |
| Success | `✓ <title> (12s)` |
| Up to date | `✓ <title> (up to date)`: the task's `status:` checks passed, so it did not run |
| Failure | full output in a red box, then `✗ <title> failed with exit code <n> (12s)` |
| Cancelled | `⊘ <title> cancelled after 12s` |
| Restarted | `↻ <title> restarted after 12s`: watch mode stopped the run for a new one; no output box |

There is one window per task. The title is the task's `desc`, else the first line of its `summary`, else its name. Parallel `deps` stack their windows. `task` calls inside shell commands print into the calling task's window ([ADR 0020](../adr/0020-pass-task-settings-as-flags.md)).

- A finished top-level window is printed for good; running windows redraw in place below, one write per update inside synchronized output marks (`\x1b[?2026h`), so terminals that support them never show a half-drawn frame.
- Commands write to a pipe inside windows, so most tools print without colors, as with `run.sh`.
- A multi-line command echoed by `--verbose` shows only as its first line; with `NO_COLOR` its other lines print as they are.
- Output that finishes within one redraw never shows: a fast task goes straight to `✓`.
- `deps` show as their own top-level windows, before the task that needs them: the stream does not say which task asked for a dep.
- In watch mode jet prints `◎ Watching <tasks> for changes; Ctrl+C stops` once and leaves out go-task's `finished running` line after each run.
- go-task's own errors (`task: Failed to run task ...`) print below the windows as they are; lines it prints only because jet passes `--verbose`, like status command results, are left out.

## Plain mode

Used when stdin or stdout is not a terminal, or `--plain` or `JET_PLAIN=1` is set. jet runs `task` directly with output untouched, as CI and AI agents see it: stdout, stderr and exit code match plain `task` byte for byte, and jet sets none of the variables in [environment.md](environment.md). With `--plain` in a terminal, task gets that terminal itself, so its own prompts still work.

Tasks with `interactive: true`, `prompt:` confirmations and var prompts always pass through, without a window.
