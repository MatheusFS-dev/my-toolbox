# uninstall-monitor

Removes the Monitor runtime and launcher that the toolbox installed.

## Behavior

Configuration under `~/.monitor` is kept. Files the toolbox does not own are left alone.

## Files it changes

`~/.monitor/runtime/` and `~/.local/bin/monitor`.

## Source and tests

- `internal/features/builtins/monitor_install_unix.go` (`uninstallMonitor`).
- Test: `go test ./internal/features/builtins -run Monitor`
