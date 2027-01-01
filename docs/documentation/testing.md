# Testing

Run from the repository root. On Linux, type `python3` where a command says `python`.

| Command | Where | Covers |
| --- | --- | --- |
| `python tests/go.py vet ./...` and `python tests/go.py test ./...` | Windows and Linux | The `tb` program. Plain `go test ./...` finds no tests |
| `python -m unittest discover -s tests/repo` | Any | `tests/go.py` |
| `python -m unittest discover -s tests/tb/setup-agents` | Windows and Linux | Agent setups and instructions |
| `PYTHONPATH=src/tb/monitor:src/tb/monitor/portable python3 -m unittest discover -s tests/tb/monitor` | Linux | Monitor (install its `requirements.txt` first) |
| `PYTHONPATH=src/shared/python python3 -m unittest discover -s tests/shared` | Linux | Alias and project tools |
| `PYTHONPATH=src/tb/stress-gpu python3 -m unittest discover -s tests/tb/stress-gpu` | Linux | stress-gpu |
| `sh tests/install/install_test.sh` | Linux | `install.sh` |
| `pwsh tests/install/install_test.ps1` | Windows (also Windows PowerShell 5.1) | `install.ps1` |
| `bash tests/install/install_local_test.sh` | Linux | Local install |
| `sh tests/release/build-release_test.sh` and `sh tests/release/release_test.sh` | Linux | Release scripts |
| `python tests/repo/output_contract_audit.py` | Any | Every list-visible tool uses the output helper |
| `tests/tb/*/*_test.sh`, `tests/shared/*_test.sh`, `*_test.ps1`, `*.cjs` | As named | Single tools, listed in each tool file |

## Known failures on this Windows setup

`python tests/go.py test ./src/cli/execution` fails in `TestInteractiveCommandForwardsDefaultArgumentsOnlyWhenConfirmed` and `TestInteractiveCommandUsesAttachedStandardStreams` with "no supported interpreter found". This was the case before the 3.0.0 cleanup.
