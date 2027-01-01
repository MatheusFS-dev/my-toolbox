# install-monitor

Installs or repairs Monitor, a supervisor for non-interactive Python scripts.

Requires: Python 3.9+.

## Behavior

- Builds an isolated virtual environment and copies the bundled runtime. A repair replaces only a runtime the toolbox owns.
- `tb update` upgrades an installed Monitor when the bundled version is newer.

Using Monitor:

```sh
monitor script.py
monitor first.py second.py
monitor "first.py --firstarg 10" "'my script.py' --name 'first run'"
monitor config
```

- Quote a script together with its arguments. Ungrouped script arguments stop the launch.
- Runs targets in order, shows a dashboard (Tab switches panels, Ctrl+C stops the target and the queue), samples CPU, memory, and NVIDIA GPU use, and writes logs and charts under each script's `runs/monitor_logs/`.
- Safeguards: crash retries with backoff, rapid-crash detection, memory-leak detection, memory-aware or scheduled restarts, and email notifications.
- `monitor config` stores SMTP credentials and defaults under `~/.monitor` with current-user-only permissions. "Edit this run" overrides them for one run.

## Files it changes

`~/.monitor/` (configuration and `runtime/`) and `~/.local/bin/monitor`.

## Source and tests

- Installer: `internal/features/builtins/monitor_install_unix.go` (`installMonitor`, `removeMonitor`).
- Runtime: `assets/payload/packages/monitor_runtime/`.
- Tests: `go test ./internal/features/builtins -run Monitor`, and with `PYTHONPATH=assets/payload/packages/monitor_runtime`, `python3 -m unittest discover -s assets/payload/packages/monitor_runtime/tests`

## Constraints

Linux and WSL only.
