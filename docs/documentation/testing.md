# Testing

Run from the repository root.

| Command | Where | Covers |
| --- | --- | --- |
| `go vet ./...` and `go test ./...` | Windows and Linux | The `tb` program |
| `python -m unittest discover -s assets/payload/packages/agent-workspace-template/tests` | Windows and Linux | Agent setups and instructions |
| `PYTHONPATH=assets/payload/packages/monitor_runtime python3 -m unittest discover -s assets/payload/packages/monitor_runtime/tests` | Linux | Monitor (install its `requirements.txt` first) |
| `PYTHONPATH=assets/payload python3 -m unittest discover -s assets/payload/packages/others/tests` | Linux | Alias and project tools |
| `PYTHONPATH=assets/payload/packages/stress_gpu_runtime python3 -m unittest discover -s assets/payload/packages/stress_gpu_runtime/tests` | Linux | stress-gpu |
| `sh tooling/local-install/install_test.sh` | Linux | `install.sh` |
| `pwsh tooling/local-install/install_test.ps1` | Windows (also Windows PowerShell 5.1) | `install.ps1` |
| `bash tooling/local-install/install_local_test.sh` | Linux | Local install |
| `sh tooling/release/build-release_test.sh` and `sh tooling/release/release_test.sh` | Linux | Release scripts |
| `python tooling/checks/output_contract_audit.py` | Any | Every list-visible tool uses the output helper |
| `tooling/checks/*_test.sh`, `*_test.ps1`, `*.cjs` | As named | Single tools, listed in each tool file |

## Known failures on this Windows setup

`go test ./internal/execution` fails in `TestInteractiveCommandForwardsDefaultArgumentsOnlyWhenConfirmed` and `TestInteractiveCommandUsesAttachedStandardStreams` with "no supported interpreter found". This was the case before the 3.0.0 cleanup.
