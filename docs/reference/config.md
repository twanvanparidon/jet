# Config reference

## User: `~/.jet/config.yaml`

Optional. A missing file or key uses the default. jet reads it when it opens the picker.

An unknown key, invalid YAML or an invalid value stops jet with an error that names the file and line, so a typo like `steps-from` does not go unnoticed.

```yaml
picker:
  steps_from: 5   # categories needed before the picker steps; 0 never steps
```

| Key | Type | Default |
| --- | --- | --- |
| `picker.steps_from` | int, 0 or more | `5` |
