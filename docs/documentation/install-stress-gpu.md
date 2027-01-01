# install-stress-gpu

Installs or repairs the NVIDIA `stress-gpu` application in an isolated virtual environment.

Requires: Python 3.10-3.14.

## Behavior

- Installs `torch==2.10.0` from the CUDA 12.8 wheel index, binary wheels only, plus the telemetry packages.
- Publishes a new runtime generation and switches to it, so a failed install keeps the previous one.
- Running `stress-gpu` asks which GPUs to use and how to run the test. `stress-gpu --uninstall` removes it.

## Files it changes

`~/.stress-gpu/` and the wrapper `~/.local/bin/stress-gpu` (Windows: `%LOCALAPPDATA%\my-toolbox\bin\stress-gpu.cmd`).

## Source and tests

- Installer: `src/tb/stress-gpu/stress_gpu_install.go`.
- Runtime: `src/tb/stress-gpu/stress_gpu_runtime/`.
- Tests: `python tests/go.py test ./src/tb/stress-gpu`, and with `PYTHONPATH=src/tb/stress-gpu`, `python3 -m unittest discover -s tests/tb/stress-gpu`

## Constraints

Needs a Python and platform with a matching wheel and an NVIDIA driver. References: <https://pytorch.org/get-started/previous-versions/>, <https://docs.nvidia.com/deploy/nvml-api/latest/>.
