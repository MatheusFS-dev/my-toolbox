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

- Installer: `internal/features/builtins/stress_gpu_install.go`.
- Runtime: `assets/payload/packages/stress_gpu_runtime/`.
- Tests: `go test ./internal/features/builtins -run StressGPU`, and with `PYTHONPATH=assets/payload/packages/stress_gpu_runtime`, `python3 -m unittest discover -s assets/payload/packages/stress_gpu_runtime/tests`

## Constraints

Needs a Python and platform with a matching wheel and an NVIDIA driver. References: <https://pytorch.org/get-started/previous-versions/>, <https://docs.nvidia.com/deploy/nvml-api/latest/>.
