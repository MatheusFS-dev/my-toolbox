# uninstall-stress-gpu

Removes the `stress-gpu` runtime and launcher that the toolbox installed.

## Behavior

Files the toolbox does not own are left alone.

## Files it changes

`~/.stress-gpu/` and the `stress-gpu` wrapper.

## Source and tests

- `internal/features/builtins/uninstall.go` and `stress_gpu_install.go`.
- Test: `go test ./internal/features/builtins -run StressGPU`
