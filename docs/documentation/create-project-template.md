# create-project-template

Merges the packaged project template into an existing directory.

Requires: Python 3.9+.

## Behavior

Checks every conflict before asking to overwrite. Destination-only files are never deleted. No backups.

## Files it changes

Files in the chosen directory.

## Source and tests

- Entry point: `assets/payload/packages/others/create_project_template.py`, template in `assets/payload/packages/others/template/`.
- Tests: with `PYTHONPATH=assets/payload`, `python3 -m unittest discover -s assets/payload/packages/others/tests`

## Constraints

Takes no command-line arguments.
