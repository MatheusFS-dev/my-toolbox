# add-alias

Creates a Bash and/or Zsh alias.

Requires: Python 3.9+.

## Behavior

Keeps all aliases inside one `# >>> TB ALIASES >>>` block, replaces an alias with the same name, and stops on a malformed block.

## Files it changes

The `TB ALIASES` block in `~/.bashrc` and/or `~/.zshrc`.

## Source and tests

- Entry point: `src/tb/add-alias/add_alias.py`.
- Tests: with `PYTHONPATH=src/shared/python`, `python3 -m unittest discover -s tests/shared`
