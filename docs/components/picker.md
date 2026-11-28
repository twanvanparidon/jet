# Picker

The picker is the interactive task menu. It replaces the `default` task with `gum filter` that each project used to carry.

## Serves

- A fuzzy filter over tasks that have a `desc`, the same set `task --list` shows ([ADR 0006](../adr/0006-show-tasks-that-have-a-desc.md)). Tasks without one still run by name.
- Steps when a project has many categories: pick `k3d`, then `start` ([ADR 0010](../adr/0010-step-the-picker-by-category.md)). The threshold comes from the user [config](config.md).
- A clean exit: cancelling runs nothing and exits `0`; going back from a step returns to the categories.

Tasks and their categories come from `task --list-all --json --nested --no-status` ([ADR 0011](../adr/0011-wrap-the-task-binary.md)). The chosen task goes through the [runner](runner.md) like any other run.
