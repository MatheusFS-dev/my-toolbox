# bootstrap-python-from-venv

Generates requirements, `pyproject.toml`, and `.python-version` from the imports in Python files.

Requires: Python 3.9+.

## Behavior

Reads sources and optionally notebooks, maps imports to distributions installed in the venv, keeps unrelated TOML, stops on ambiguous input, offers backups, and can run `uv lock`.

## Files it changes

`requirements.txt`, `pyproject.toml`, `.python-version`, and `uv.lock` when chosen.

## Source and tests

- Entry point: `assets/payload/packages/others/bootstrap_python_from_venv.py`.
- Tests: with `PYTHONPATH=assets/payload`, `python3 -m unittest discover -s assets/payload/packages/others/tests`
