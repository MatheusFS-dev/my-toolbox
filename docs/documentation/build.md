# Building and releasing

Needs Go 1.25.8 (see `go.mod`) and Python 3.9 or newer.

## Local build

```sh
./install-local.sh      # Linux x64, ARM64, WSL
```

```powershell
./install-local.ps1     # Windows x64
```

Both stage a timestamped local version, check `tb`, and activate it through the normal wrapper. The number is never below `tooling/release/minimum-version`, so later installers and `tb update` accept it.

## Release archives

```sh
tooling/release/build-release.sh 3.0.0 dist
```

Produces the Linux x64, Linux ARM64, and Windows x64 archives with SHA-256 files, `version.txt`, `agent-configs-portable.zip`, and the portable Monitor package.

## Releasing

The user runs `bash release.sh` from the repository root. Agents never run it, commit, push, or watch CI (see `AGENTS.md`). The controller is `tooling/release/release.sh` (`--message`, `--version`, `--watch <sha>`, `--suggest-version`, `--json`). Release and Pages workflows are in `.github/workflows/`.
