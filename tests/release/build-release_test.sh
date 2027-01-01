#!/bin/sh
set -eu

repository_root=$(unset CDPATH; cd -- "$(dirname "$0")/../.." && pwd)
temporary_root=$(mktemp -d)
test_symlink="$repository_root/src/tb/create-project-template/template/.release-symlink-test"
cleanup() {
    rm -f "$test_symlink"
    rm -rf "$temporary_root"
}
trap cleanup EXIT HUP INT TERM
tomli_assets='shared/python/tomli/LICENSE
shared/python/tomli/__init__.py
shared/python/tomli/_parser.py
shared/python/tomli/_re.py
shared/python/tomli/_types.py
shared/python/tomli/py.typed'
# The installed top level is fixed, and no test or source file is shipped.
check_layout() {
    archive=$1
    binary=$2
    listed=$3
    names=$(printf '%s\n' "$listed" | cut -d/ -f1 | LC_ALL=C sort -u | tr '\n' ' ')
    expected=$(printf '%s\n' "$binary" commands.json completions shared tools version.txt | LC_ALL=C sort | tr '\n' ' ')
    if [ "$names" != "$expected" ]; then
        printf '%s has top-level entries %s, want %s.\n' "$archive" "$names" "$expected" >&2
        exit 1
    fi
    if printf '%s\n' "$listed" | grep -E '\.go$|(^|/)testdata(/|$)' >/dev/null; then
        printf '%s ships Go source or test data.\n' "$archive" >&2
        exit 1
    fi
    if printf '%s\n' "$listed" | grep -E '(^|/)tests/' | grep -v '^tools/create-project-template/template/tests/' >/dev/null; then
        printf '%s ships test files.\n' "$archive" >&2
        exit 1
    fi
    printf '%s\n' "$listed" | python3 -c 'import json, sys
entries = set(sys.stdin.read().split("\n"))
catalog = json.load(open(sys.argv[1], encoding="utf-8"))
for command in catalog["commands"]:
    for entrypoint in command["entrypoints"].values():
        if entrypoint[0] != "builtin" and entrypoint[1] not in entries:
            sys.exit("missing entrypoint " + entrypoint[1])' "$repository_root/src/tb/commands.json"
}

# Every shipped source file must appear in the archive under its installed name.
check_complete() {
    archive=$1
    listed=$2
    (
        cd "$repository_root/src"
        find tb shared \( -type d \( -name .git -o -name __pycache__ -o -name testdata \) -prune \) -o \
            \( ! -name .git ! -name '*.pyc' ! -name '*.pyo' ! -name '*.go' ! -path tb/commands.json \
            ! -path 'tb/overleaf-sync/gui/*' \( -type f -o -type l \) \) -print
    ) | sed 's#^tb/#tools/#' | while IFS= read -r relative_path; do
        if ! printf '%s\n' "$listed" | grep -Fx "$relative_path" >/dev/null; then
            printf '%s is missing packaged asset %s.\n' "$archive" "$relative_path" >&2
            exit 1
        fi
    done
}

if [ -e "$test_symlink" ] || [ -L "$test_symlink" ]; then
    printf 'Release symlink fixture path already exists: %s\n' "$test_symlink" >&2
    exit 1
fi
ln -s README.md "$test_symlink"

# The release layout is independent of Go compilation, so a fixed compiler
# fixture keeps this regression test focused on the archives users download.
mkdir -p "$temporary_root/bin" "$temporary_root/dist"
ln -s "$repository_root/tests/release/testdata/go" "$temporary_root/bin/go"
mkdir -p "$temporary_root/stale"
printf 'stale\n' > "$temporary_root/stale/stale-entry.txt"
(
    cd "$temporary_root/stale"
    zip -q "$temporary_root/dist/toolbox-windows-amd64.zip" stale-entry.txt
)
for platform in linux-amd64 linux-arm64; do
    tar -C "$temporary_root/stale" -czf "$temporary_root/dist/toolbox-$platform.tar.gz" stale-entry.txt
done
(
    cd "$temporary_root/stale"
    zip -q "$temporary_root/dist/agent-configs-portable.zip" stale-entry.txt
)

# Every invalid input must leave existing output intact and never invoke Go.
export TB_TEST_GO_CALL_LOG="$temporary_root/go-calls"
output_before=$(cksum "$temporary_root/dist/"*)
expect_invalid() {
    if PATH="$temporary_root/bin:$PATH" sh "$repository_root/src/release/build-release.sh" "$@" > "$temporary_root/error" 2>&1; then
        printf 'Release unexpectedly accepted invalid arguments: %s\n' "$*" >&2
        exit 1
    fi
    if [ -e "$TB_TEST_GO_CALL_LOG" ]; then
        printf 'Release invoked Go before completing input validation.\n' >&2
        exit 1
    fi
    if [ "$(cksum "$temporary_root/dist/"*)" != "$output_before" ] ||
        [ "$(find "$temporary_root/dist" -type f | wc -l)" -ne 4 ]; then
        printf 'Invalid release input changed existing output.\n' >&2
        exit 1
    fi
}
expect_invalid
expect_invalid 3.0.0
expect_invalid 3.0.0 "$temporary_root/dist" extra
for invalid_version in '' v3.0.0 03.0.0 3.00.0 3.0.00 3.0 3.0.0.1; do
    expect_invalid "$invalid_version" "$temporary_root/dist"
done
expect_invalid 3.0.0 ''
expect_invalid 3.0.0 "$temporary_root/dist/toolbox-windows-amd64.zip"

# Resolve relative paths with spaces and an inherited CDPATH.
(
    cd "$temporary_root/stale"
    zip -q "$temporary_root/dist/monitor-portable.zip" stale-entry.txt
)
(
    cd "$temporary_root"
    CDPATH="$temporary_root" PATH="$temporary_root/bin:$PATH" sh "$repository_root/src/release/build-release.sh" \
        3.0.0 'dist'
)

for platform in linux-amd64 linux-arm64; do
    archive="$temporary_root/dist/toolbox-$platform.tar.gz"
    entries=$(tar -tzf "$archive")
    if printf '%s\n' "$entries" | grep -E '^stale-entry.txt$' >/dev/null; then
        printf '%s contains a stale entry.\n' "$archive" >&2
        exit 1
    fi

    # The updater rejects a root directory header because it resolves to the
    # extraction destination itself. Release archives must omit that header.
    if printf '%s\n' "$entries" | grep -Fx './' >/dev/null; then
        printf '%s contains the unsafe root entry ./\n' "$archive" >&2
        exit 1
    fi
    if printf '%s\n' "$entries" | grep -E '(^|/)__pycache__/|\.py[co]$' >/dev/null; then
        printf '%s contains generated Python bytecode.\n' "$archive" >&2
        exit 1
    fi
    if printf '%s\n' "$entries" | grep -E '(^|/)\.git(/|$)' >/dev/null; then
        printf '%s contains checkout metadata.\n' "$archive" >&2
        exit 1
    fi

    if printf '%s\n' "$entries" | grep -E '^libexec/' >/dev/null; then
        printf '%s still ships a libexec directory.\n' "$archive" >&2
        exit 1
    fi
    for required_entry in tb commands.json completions/ completions/_tb completions/tb.bash completions/tb.ps1 tools/ shared/ tools/ssh-tools/direct_link.py shared/python/toolbox_output.py tools/macros/autohotkey/paste_screenshot_path.ahk tools/macros/autohotkey/paste_screenshot_path.json version.txt; do
        if ! printf '%s\n' "$entries" | grep -Fx "$required_entry" >/dev/null; then
            printf '%s is missing %s.\n' "$archive" "$required_entry" >&2
            exit 1
        fi
    done
    for tomli_asset in $tomli_assets; do
        if ! printf '%s\n' "$entries" | grep -Fx "$tomli_asset" >/dev/null; then
            printf '%s is missing required Tomli asset %s.\n' \
                "$archive" "$tomli_asset" >&2
            exit 1
        fi
    done

    check_layout "$archive" tb "$entries"
    check_complete "$archive" "$entries"
done
if ! tar -tvzf "$temporary_root/dist/toolbox-linux-amd64.tar.gz" \
    tools/create-project-template/template/.release-symlink-test | grep '^l' >/dev/null; then
    printf 'Linux release did not preserve the template symlink.\n' >&2
    exit 1
fi

windows_archive="$temporary_root/dist/toolbox-windows-amd64.zip"
windows_entries=$(unzip -Z1 "$windows_archive")
if printf '%s\n' "$windows_entries" | grep -Fx 'stale-entry.txt' >/dev/null; then
    printf 'Windows release retained an entry from an older archive.\n' >&2
    exit 1
fi
if printf '%s\n' "$windows_entries" | grep -E '^libexec/' >/dev/null; then
    printf 'Windows release still ships a libexec directory.\n' >&2
    exit 1
fi
for required_entry in tb.exe commands.json completions/ completions/_tb completions/tb.bash completions/tb.ps1 tools/ shared/ tools/ssh-tools/direct_link.py shared/python/toolbox_output.py tools/macros/autohotkey/paste_screenshot_path.ahk tools/macros/autohotkey/paste_screenshot_path.json version.txt; do
    if ! printf '%s\n' "$windows_entries" | grep -Fx "$required_entry" >/dev/null; then
        printf '%s is missing %s.\n' "$windows_archive" "$required_entry" >&2
        exit 1
    fi
done
for tomli_asset in $tomli_assets; do
    if ! printf '%s\n' "$windows_entries" | grep -Fx "$tomli_asset" >/dev/null; then
        printf '%s is missing required Tomli asset %s.\n' \
            "$windows_archive" "$tomli_asset" >&2
        exit 1
    fi
done
if ! zipinfo -l "$windows_archive" tools/create-project-template/template/.release-symlink-test | grep '^l' >/dev/null; then
    printf 'Windows release did not preserve the template symlink.\n' >&2
    exit 1
fi
check_layout "$windows_archive" tb.exe "$windows_entries"
check_complete "$windows_archive" "$windows_entries"
if printf '%s\n' "$windows_entries" | grep -E '(^|/)__pycache__/|\.py[co]$' >/dev/null; then
    printf 'Windows release contains generated Python bytecode.\n' >&2
    exit 1
fi
if printf '%s\n' "$windows_entries" | grep -E '(^|/)\.git(/|$)' >/dev/null; then
    printf 'Windows release contains checkout metadata.\n' >&2
    exit 1
fi

portable_archive="$temporary_root/dist/agent-configs-portable.zip"
portable_entries=$(unzip -Z1 "$portable_archive")
if printf '%s\n' "$portable_entries" | grep -Fx 'stale-entry.txt' >/dev/null; then
    printf 'Portable agent configuration archive retained an older entry.\n' >&2
    exit 1
fi
for required_entry in \
    agent-configs-portable/ \
    agent-configs-portable/README.md \
    agent-configs-portable/home/ \
    agent-configs-portable/home/.codex/ \
    agent-configs-portable/home/.codex/config.toml \
    agent-configs-portable/home/.claude/ \
    agent-configs-portable/home/.claude/CLAUDE.md \
    agent-configs-portable/home/.claude/settings.json \
    agent-configs-portable/home/.claude/statusline.py \
    agent-configs-portable/home/.gemini/ \
    agent-configs-portable/home/.gemini/GEMINI.md \
    agent-configs-portable/home/.gemini/antigravity-cli/ \
    agent-configs-portable/home/.gemini/antigravity-cli/settings.json \
    agent-configs-portable/home/.gemini/antigravity-cli/statusline.py; do
    if ! printf '%s\n' "$portable_entries" | grep -Fx "$required_entry" >/dev/null; then
        printf 'Portable agent configuration archive is missing %s.\n' "$required_entry" >&2
        exit 1
    fi
done
for agent_and_skills in \
    codex:.codex/skills \
    claude:.claude/skills \
    antigravity:.gemini/antigravity-cli/skills; do
    for skill_path in "$repository_root"/src/tb/setup-agents/skills/*; do
        skill_name=$(basename "$skill_path")
        required_entry="agent-configs-portable/home/${agent_and_skills#*:}/$skill_name/SKILL.md"
        if ! printf '%s\n' "$portable_entries" | grep -Fx "$required_entry" >/dev/null; then
            printf 'Portable agent configuration archive is missing %s.\n' "$required_entry" >&2
            exit 1
        fi
    done
done
if unzip -p "$portable_archive" agent-configs-portable/home/.codex/config.toml |
    grep -F '{{GLOBAL_INSTRUCTIONS}}' >/dev/null; then
    printf 'Portable Codex configuration has an unresolved instructions marker.\n' >&2
    exit 1
fi
unzip -p "$portable_archive" agent-configs-portable/home/.codex/config.toml |
    python3 -c 'import sys; import tomllib; tomllib.loads(sys.stdin.read())'
unzip -p "$portable_archive" agent-configs-portable/home/.claude/CLAUDE.md |
    cmp "$repository_root/src/tb/setup-agents/claude/instructions/global.md" -
# The copied setup runs no plugin command, so its settings carry the hooks.
unzip -p "$portable_archive" agent-configs-portable/home/.claude/settings.json |
    python3 -c 'import json, sys; hooks = json.load(sys.stdin)["hooks"]; hooks["UserPromptSubmit"]; hooks["PostToolUse"]'
unzip -p "$portable_archive" agent-configs-portable/home/.gemini/GEMINI.md |
    cmp "$repository_root/src/tb/setup-agents/antigravity/instructions/global.md" -
if ! unzip -p "$portable_archive" agent-configs-portable/README.md |
    grep -F 'Python 3 is required only for the Claude Code and Antigravity CLI status lines.' >/dev/null; then
    printf 'Portable agent configuration archive does not document its status-line Python requirement.\n' >&2
    exit 1
fi
if printf '%s\n' "$portable_entries" | grep -E '(^|/)\.git(/|$)|(^|/)__pycache__/|\.py[co]$' >/dev/null; then
    printf 'Portable agent configuration archive contains checkout metadata or Python bytecode.\n' >&2
    exit 1
fi

monitor_archive="$temporary_root/dist/monitor-portable.zip"
python3 - "$monitor_archive" "$temporary_root" <<'PY'
import json
from pathlib import Path
import sys
import zipfile

archive = Path(sys.argv[1])
destination = Path(sys.argv[2]) / 'monitor-extracted'
expected = {
    'monitor-portable/README.md',
    'monitor-portable/AI_PROMPT.txt',
    'monitor-portable/example_submit.py',
    'monitor-portable/monitor-gmail.json',
    'monitor-portable/portable_monitor/__init__.py',
    'monitor-portable/portable_monitor/runner.py',
    'monitor-portable/portable_monitor/emailer.py',
    'monitor-portable/portable_monitor/toolbox_output.py',
}
with zipfile.ZipFile(archive) as package:
    assert {name for name in package.namelist() if not name.endswith('/')} == expected
    config = json.loads(package.read('monitor-portable/monitor-gmail.json'))
    assert config == {'sender': '', 'app_password': '', 'recipients': []}
    package.extractall(destination)
PY
(
    cd "$temporary_root/monitor-extracted/monitor-portable"
    env -u PYTHONPATH python3 -c 'from portable_monitor import run; assert callable(run)'
)

(
    cd "$temporary_root/monitor-extracted/monitor-portable"
    env -u PYTHONPATH python3 - <<'PYTEST'
import json
from pathlib import Path
import runpy
from unittest.mock import patch

Path('target.py').write_text("from pathlib import Path\nPath('ran').write_text('once')\n")
Path('monitor-gmail.json').write_text(json.dumps({'sender': 'sender@example.com', 'app_password': 'secret', 'recipients': ['to@example.com']}))
with patch('smtplib.SMTP_SSL') as smtp:
    smtp.return_value.__enter__.return_value.send_message.return_value = {}
    try:
        runpy.run_path('example_submit.py', run_name='__main__')
    except SystemExit as result:
        assert result.code == 0
    else:
        raise AssertionError('Example did not return an exit status')
    smtp.return_value.__enter__.return_value.send_message.assert_called_once()
assert Path('ran').read_text() == 'once'
PYTEST
)
