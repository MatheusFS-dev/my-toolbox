#!/bin/sh
# Copy the installed layout, without the program binary and version.txt, into an
# existing empty folder: commands.json, completions/, tools/, and shared/.
set -eu

if [ "$#" -ne 1 ] || [ ! -d "$1" ]; then
    printf 'Usage: sh src/release/stage-payload.sh EXISTING_EMPTY_FOLDER\n' >&2
    exit 1
fi
# shellcheck disable=SC1007
destination=$(CDPATH= cd -- "$1" && pwd)
# shellcheck disable=SC1007
source_root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)

mkdir "$destination/tools" "$destination/shared"
cp "$source_root/tb/commands.json" "$destination/commands.json"
cp -R "$source_root/cli/completions" "$destination/completions"
tar -C "$source_root/tb" -cf - . | tar -C "$destination/tools" -xf -
tar -C "$source_root/shared" -cf - . | tar -C "$destination/shared" -xf -
rm -f "$destination/tools/commands.json"
rm -rf "$destination/tools/overleaf-sync/gui"

find "$destination/tools" "$destination/shared" -name .git -prune -exec rm -rf {} +
find "$destination/tools" "$destination/shared" -type d \( -name __pycache__ -o -name testdata \) -prune -exec rm -rf {} +
find "$destination/tools" "$destination/shared" -type f \( -name '*.go' -o -name '*.pyc' -o -name '*.pyo' \) -delete
find "$destination/tools" "$destination/shared" -mindepth 1 -depth -type d -empty -delete
