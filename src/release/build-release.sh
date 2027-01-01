#!/bin/sh
set -eu

if [ "$#" -ne 2 ]; then
    printf 'Usage: src/release/build-release.sh VERSION OUTPUT_DIRECTORY\n' >&2
    exit 1
fi

version=$1
output_directory=$2
major=${version%%.*}
remainder=${version#*.}
minor=${remainder%%.*}
patch=${remainder#*.}
case "$version" in *.*.*) ;; *) printf 'Version must be a canonical three-part version.\n' >&2; exit 1 ;; esac
for component in "$major" "$minor" "$patch"; do
    case "$component" in ''|*[!0-9]*|0[0-9]*) printf 'Version must be a canonical three-part version.\n' >&2; exit 1 ;; esac
done

if [ -z "$output_directory" ] || { [ -e "$output_directory" ] && [ ! -d "$output_directory" ]; }; then
    printf 'Output directory must be a nonempty directory path.\n' >&2
    exit 1
fi
# The empty assignment prevents inherited CDPATH output from contaminating pwd.
# shellcheck disable=SC1007
repository_root=$(CDPATH= cd -- "$(dirname "$0")/../.." && pwd)
mkdir -p "$output_directory"
# shellcheck disable=SC1007
output_directory=$(CDPATH= cd -P -- "$output_directory" && pwd)
temporary_root=$(mktemp -d)
cleanup() {
    rm -rf "$temporary_root"
}
trap cleanup EXIT HUP INT TERM

build_payload() {
    platform=$1
    goos=$2
    goarch=$3
    binary_name=$4
    payload="$temporary_root/$platform"
    mkdir -p "$payload"
    (
        cd "$repository_root"
        GOOS=$goos GOARCH=$goarch CGO_ENABLED=0 go build \
            -trimpath -ldflags "-s -w -X main.version=$version" \
            -o "$payload/$binary_name" ./src/cli
    )
    sh "$repository_root/src/release/stage-payload.sh" "$payload"
    printf '%s\n' "$version" > "$payload/version.txt"
}

build_payload linux-amd64 linux amd64 tb
build_payload linux-arm64 linux arm64 tb
build_payload windows-amd64 windows amd64 tb.exe

for platform in linux-amd64 linux-arm64; do
    archive="toolbox-$platform.tar.gz"
    tar -C "$temporary_root/$platform" -czf "$output_directory/$archive" \
        tb commands.json completions tools shared version.txt
    (
        cd "$output_directory"
        sha256sum "$archive" > "$archive.sha256"
    )
done

archive=toolbox-windows-amd64.zip
(
    cd "$temporary_root/windows-amd64"
    zip -qry "$temporary_root/$archive" .
)
mv "$temporary_root/$archive" "$output_directory/$archive"
(
    cd "$output_directory"
    sha256sum "$archive" > "$archive.sha256"
)

template_root="$repository_root/src/tb/setup-agents"
portable_root="$temporary_root/agent-configs-portable"
portable_home="$portable_root/home"
codex_root="$template_root/codex"
claude_root="$template_root/claude"
antigravity_root="$template_root/antigravity"
skills_root=$(dirname "$codex_root")/skills
for required in "$skills_root" "$codex_root/instructions/global.md" \
    "$codex_root/configs/config.toml.template" \
    "$claude_root/instructions/global.md" \
    "$claude_root/configs/settings.json" "$claude_root/configs/statusline.py" \
    "$claude_root/configs/hooks.json" \
    "$antigravity_root/instructions/global.md" \
    "$antigravity_root/configs/settings.json" "$antigravity_root/configs/statusline.py"; do
    if [ ! -e "$required" ]; then
        printf 'Agent workspace template is missing a required portable-package source.\n' >&2
        exit 1
    fi
done

mkdir -p "$portable_home/.codex/skills" \
    "$portable_home/.claude/skills" \
    "$portable_home/.gemini/antigravity-cli/skills"
python3 - "$codex_root" "$portable_home/.codex/config.toml" <<'PY'
from pathlib import Path
import sys
import tomllib

template_root = Path(sys.argv[1])
destination = Path(sys.argv[2])
marker = "{{GLOBAL_INSTRUCTIONS}}"
template = (template_root / "configs" / "config.toml.template").read_text(
    encoding="utf-8"
)
instructions = (template_root / "instructions" / "global.md").read_text(encoding="utf-8")

if template.count(marker) != 1:
    raise RuntimeError("Codex configuration template must contain one global-instructions marker.")
if "'''" in instructions:
    raise RuntimeError("Global instructions cannot contain three consecutive single quotes.")

rendered = template.replace(marker, instructions)
tomllib.loads(rendered)
destination.write_text(rendered, encoding="utf-8")
PY
cp -R "$skills_root/." "$portable_home/.codex/skills"

cp "$claude_root/instructions/global.md" "$portable_home/.claude/CLAUDE.md"
# The plugin gives an installed setup its hooks. A hand copy has no plugin step.
python3 - "$claude_root/configs" "$portable_home/.claude/settings.json" <<'PY'
import json
from pathlib import Path
import sys

configs = Path(sys.argv[1])
settings = json.loads((configs / "settings.json").read_text(encoding="utf-8"))
settings.update(json.loads((configs / "hooks.json").read_text(encoding="utf-8")))
text = json.dumps(settings, indent=2, ensure_ascii=False) + "\n"
Path(sys.argv[2]).write_text(text, encoding="utf-8")
PY
cp "$claude_root/configs/statusline.py" "$portable_home/.claude/statusline.py"
cp -R "$skills_root/." "$portable_home/.claude/skills"

mkdir -p "$portable_home/.gemini/antigravity-cli"
cp "$antigravity_root/instructions/global.md" "$portable_home/.gemini/GEMINI.md"
cp "$antigravity_root/configs/settings.json" \
    "$portable_home/.gemini/antigravity-cli/settings.json"
cp "$antigravity_root/configs/statusline.py" \
    "$portable_home/.gemini/antigravity-cli/statusline.py"
cp -R "$skills_root/." "$portable_home/.gemini/antigravity-cli/skills"
# Skill scripts may have been imported earlier in CI, leaving bytecode behind.
find "$portable_home" -type d -name __pycache__ -prune -exec rm -rf {} +
find "$portable_home" -type f \( -name '*.pyc' -o -name '*.pyo' \) -delete

cat > "$portable_root/README.md" <<'EOF'
# Portable Agent Configuration Package

This package configures Codex, Claude Code, and Antigravity CLI without
installing my-toolbox, packages, or system software.

Close those agents before copying files. The `home/` folder mirrors your user
home directory. Copy its contents into `%USERPROFILE%` on Windows or `$HOME`
on Linux. Back up existing `.codex`, `.claude`, and `.gemini` folders first, then
replace them with the folders in `home/`.

The package contains:

- `.codex/config.toml` and skills
- `.claude/CLAUDE.md`, settings, status line, and skills
- `.gemini/GEMINI.md`, Antigravity CLI settings, status line, and skills

Python 3 is required only for the Claude Code and Antigravity CLI status lines.
The remaining instructions, settings, and skills can still be copied when it
is unavailable.

No administrator account or `sudo` is required as long as you can write to
your own home directory.
EOF

archive=agent-configs-portable.zip
(
    cd "$temporary_root"
    zip -qry "$temporary_root/$archive" agent-configs-portable
)
mv "$temporary_root/$archive" "$output_directory/$archive"
printf '%s\n' "$version" > "$output_directory/version.txt"

monitor_source="$repository_root/src/tb/monitor/portable"
monitor_root="$temporary_root/monitor-portable"
mkdir -p "$monitor_root/portable_monitor"
for name in README.md AI_PROMPT.txt example_submit.py monitor-gmail.json; do
    cp "$monitor_source/$name" "$monitor_root/$name"
done
for name in __init__.py runner.py emailer.py toolbox_output.py; do
    cp "$monitor_source/portable_monitor/$name" "$monitor_root/portable_monitor/$name"
done
(
    cd "$temporary_root"
    zip -qry "$temporary_root/monitor-portable.zip" monitor-portable
)
mv "$temporary_root/monitor-portable.zip" "$output_directory/monitor-portable.zip"
