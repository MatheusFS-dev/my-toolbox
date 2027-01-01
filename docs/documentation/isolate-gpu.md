# isolate-gpu

Reserves non-desktop NVIDIA GPUs from GDM and Xorg by anchoring the desktop to its active GPU.

Requires: Bash; sudo; Ubuntu 24.04 or 26.04; nvidia-smi; awk; cat; chmod; grep; install; mkdir; mktemp; pgrep; rm; sha256sum; systemctl; tr.

## Behavior

A menu offers status, preview (dry run), apply, and undo. Undo checks the stored SHA-256 of the managed file before removing it.

## Files it changes

`/etc/X11/xorg.conf.d/90-tb-isolate-gpu.conf` and `/var/lib/my-toolbox/isolate-gpu.sha256`.

## Source and tests

- Entry point: `assets/payload/packages/scripts/utils/isolate_gpu.sh`.
- Test: `bash tooling/checks/gpu-isolation_test.sh`

## Constraints

Native Linux with GDM and Xorg.
