# uninstall-stress-gpu

Removes the `stress-gpu` runtime and launcher that the toolbox installed.

## Behavior

Files the toolbox does not own are left alone.

## Files it changes

`~/.stress-gpu/` and the `stress-gpu` wrapper.

## Source and tests

- `src/cli/builtins/uninstall.go` and `src/tb/stress-gpu/stress_gpu_install.go`.
- Test: `python tests/go.py test ./src/tb/stress-gpu`
