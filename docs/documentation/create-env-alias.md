# create-env-alias

Creates a Bash or Zsh alias that activates a chosen `.venv`.

Requires: Python 3.9+.

## Behavior

Validates the environment and the name, previews the change, confirms replacements separately, and can back up conflicting files.

## Files it changes

`~/.bashrc` and/or `~/.zshrc`.

## Source and tests

- Entry point: `assets/payload/packages/others/create_env_alias.py`.
- Tests: with `PYTHONPATH=assets/payload`, `python3 -m unittest discover -s assets/payload/packages/others/tests`
