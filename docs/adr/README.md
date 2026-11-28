# Architecture decision log

Every decision about jet, one [MADR](https://adr.github.io/madr/) file each. Add a new decision as the next number; replace one by marking it `superseded by ADR NNNN` instead of editing it.

| ADR | Decision | Status | Date |
| --- | --- | --- | --- |
| [0001](0001-embed-go-task-and-charm-libraries.md) | Embed go-task and the Charm libraries | superseded by [0011](0011-wrap-the-task-binary.md) | 2026-11-28 |
| [0002](0002-drop-in-replacement-for-task-cli.md) | Make jet a drop-in replacement for the task CLI | accepted | 2026-11-28 |
| [0003](0003-live-output-window-for-every-command.md) | Show every command in a live output window | superseded by [0012](0012-window-per-task-from-the-output-stream.md) | 2026-11-28 |
| [0004](0004-plain-text-messages-styled-by-jet.md) | Style plain text messages in jet | superseded by [0018](0018-github-style-message-markers.md) | 2026-11-28 |
| [0005](0005-optional-user-config.md) | Keep config to one optional user file | accepted | 2026-11-28 |
| [0006](0006-show-tasks-that-have-a-desc.md) | Show only tasks that have a desc | accepted | 2026-11-28 |
| [0007](0007-serialize-watch-runs.md) | Serialize watch runs in jet | deprecated | 2026-11-28 |
| [0008](0008-scaffold-empty-taskfiles.md) | Scaffold empty Taskfiles | accepted | 2026-11-28 |
| [0009](0009-prompt-for-required-vars.md) | Prompt for required vars and task prompts | superseded by [0011](0011-wrap-the-task-binary.md) | 2026-11-28 |
| [0010](0010-step-the-picker-by-category.md) | Step the picker by category | accepted | 2026-11-28 |
| [0011](0011-wrap-the-task-binary.md) | Wrap the task binary | accepted | 2026-11-28 |
| [0012](0012-window-per-task-from-the-output-stream.md) | Show a window per task from task's output stream | accepted | 2026-11-28 |
| [0013](0013-run-task-in-a-pseudo-terminal.md) | Run task in a pseudo-terminal | accepted | 2026-11-28 |
| [0014](0014-keep-go-task-as-the-runner.md) | Keep go-task as the runner | accepted | 2026-11-28 |
| [0015](0015-nested-windows-for-shell-task-calls.md) | Nest windows for task calls from shell commands | superseded by [0020](0020-pass-task-settings-as-flags.md) | 2026-11-28 |
| [0016](0016-track-issues-as-markdown-in-the-repo.md) | Track issues as Markdown in the repo | accepted | 2026-11-28 |
| [0017](0017-test-with-go-tests-and-testscript.md) | Test with Go tests and testscript, not BDD | accepted | 2026-11-28 |
| [0018](0018-github-style-message-markers.md) | Mark messages GitHub style | accepted | 2026-11-28 |
| [0019](0019-drop-gitnexus.md) | Drop GitNexus | accepted | 2026-11-28 |
| [0020](0020-pass-task-settings-as-flags.md) | Pass task settings as flags, not environment | accepted | 2026-11-28 |
