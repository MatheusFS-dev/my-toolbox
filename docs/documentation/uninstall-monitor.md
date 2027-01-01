# uninstall-monitor

Removes the Monitor runtime and launcher that the toolbox installed.

## Behavior

Configuration under `~/.monitor` is kept. Files the toolbox does not own are left alone.

## Files it changes

`~/.monitor/runtime/` and `~/.local/bin/monitor`.

## Source and tests

- `src/tb/monitor/monitor_install_unix.go` (`Uninstall`).
- Test: `python tests/go.py test ./src/tb/monitor`
