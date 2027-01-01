# create-project-template

Merges the packaged project template into an existing directory.

Requires: Python 3.9+.

## Behavior

Checks every conflict before asking to overwrite. Destination-only files are never deleted. No backups.

## Files it changes

Files in the chosen directory.

## Source and tests

- Entry point: `src/tb/create-project-template/create_project_template.py`, template in `src/tb/create-project-template/template/`.
- Tests: with `PYTHONPATH=src/shared/python`, `python3 -m unittest discover -s tests/shared`

## Constraints

Takes no command-line arguments.
