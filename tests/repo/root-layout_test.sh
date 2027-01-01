#!/bin/sh
# The repository root holds only what GitHub, Git, Go, and the agents require there.
set -eu

# shellcheck disable=SC1007
repository_root=$(CDPATH= cd -- "$(dirname "$0")/../.." && pwd)
expected='.claude-plugin .gitattributes .github .gitignore AGENTS.md CITATION.cff CLAUDE.md LICENSE README.md docs go.mod go.sum install-local.ps1 install-local.sh release.ps1 release.sh src tests'

# Tracked and unignored files that exist on disk, reduced to their root entry.
actual=$(
    cd "$repository_root"
    git ls-files --cached --others --exclude-standard | while IFS= read -r path; do
        if [ -e "$path" ] || [ -L "$path" ]; then
            printf '%s\n' "${path%%/*}"
        fi
    done | LC_ALL=C sort -u
)
wanted=$(printf '%s\n' "$expected" | tr ' ' '\n' | LC_ALL=C sort)

extra=$(printf '%s\n' "$actual" | while IFS= read -r name; do
    printf '%s\n' "$wanted" | grep -Fqx "$name" || printf '%s ' "$name"
done)
missing=$(printf '%s\n' "$wanted" | while IFS= read -r name; do
    printf '%s\n' "$actual" | grep -Fqx "$name" || printf '%s ' "$name"
done)

if [ -n "$extra$missing" ]; then
    printf 'Repository root differs. Extra: %s Missing: %s\n' "${extra:-none}" "${missing:-none}" >&2
    exit 1
fi

# Tests live in tests/. The two exceptions are listed in AGENTS.md.
misplaced=$(
    cd "$repository_root"
    git ls-files --cached --others --exclude-standard -- src | while IFS= read -r path; do
        [ -e "$path" ] || continue
        case $path in
            src/tb/setup-agents/skills/teach-me-im-an-idiot/scripts/diagrams/render.test.mjs) ;;
            src/tb/create-project-template/template/tests/*) ;;
            *_test.* | */test_*.py | *.test.* | */testdata/*) printf '%s\n' "$path" ;;
        esac
    done
)
if [ -n "$misplaced" ]; then
    printf 'These tests belong in tests/:\n%s\n' "$misplaced" >&2
    exit 1
fi
printf 'Repository root is clean.\n'
