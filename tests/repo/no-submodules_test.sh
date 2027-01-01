#!/bin/sh
# Guards the centralized layout: bundled packages are plain tracked files, never submodules.
set -eu

# shellcheck disable=SC1007
repository_root=$(CDPATH= cd -- "$(dirname "$0")/../.." && pwd)
cd "$repository_root"

fail() {
    printf '%s\n' "$1" >&2
    exit 1
}

[ ! -e .gitmodules ] || fail '.gitmodules exists.'

gitlinks=$(git ls-files -s | awk '$1 == "160000" { print $4 }')
[ -z "$gitlinks" ] || fail "Submodule entries remain in the index: $gitlinks"

git ls-files --error-unmatch \
    src/tb/setup-agents/codex/install_linux.py \
    src/tb/setup-agents/codex/install_windows.py \
    >/dev/null 2>&1 || fail 'Bundled package files are not tracked directly.'

nested_git=$(find src -name .git)
[ -z "$nested_git" ] || fail "Nested Git metadata remains: $nested_git"

for name in README.md LICENSE .gitignore CITATION.cff CODE_OF_CONDUCT.md AGENTS.md CLAUDE.md .github docs; do
    path="src/tb/setup-agents/$name"
    if [ -e "$path" ] || [ -L "$path" ]; then
        fail "Repository-level file belongs at the my-toolbox root, not in $path."
    fi
done

if grep -rn 'submodules:' .github/workflows >/dev/null; then
    fail 'A workflow still checks out submodules.'
fi

printf 'No submodules found.\n'
