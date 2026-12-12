#!/bin/sh
set -eu

repo_root=$(CDPATH='' cd -- "$(dirname "$0")" && pwd)
# shellcheck disable=SC1091
. "$repo_root/assets/payload/packages/scripts/lib/toolbox_output.sh"
tb_output_init install-local

fail() {
    tb_error "$1"
    exit 1
}

# Sets release_tag from the github.com redirect, because the REST API
# rate-limits anonymous clients. Returns 1 when no safe tag is found.
resolve_latest_tag() {
    latest_url=$(curl -fsSL -o /dev/null -w '%{url_effective}' "https://github.com/MatheusFS-dev/my-toolbox/releases/latest") || return 1
    release_tag=${latest_url##*/releases/tag/}
    [ "$release_tag" != "$latest_url" ] || { printf 'The latest release redirect did not resolve to a tag.\n' >&2; return 1; }
    case "$release_tag" in
        v[0-9]*.[0-9]*.[0-9]*) ;;
        *) printf 'Release tag is not a safe three-part version: %s\n' "$release_tag" >&2; return 1 ;;
    esac
    case "$release_tag" in */*|*[!0-9.v]*) printf 'Release tag is not a safe three-part version: %s\n' "$release_tag" >&2; return 1 ;; esac
}

# The command examples intentionally keep shell variables literal for copying.
# shellcheck disable=SC2016
show_path_guide() {
    printf '\nIf tb is not recognized, add it to PATH:\n\n'
    printf '  Current terminal\n  %s\n\n' 'export PATH="$HOME/.local/bin:$PATH"'
    printf '  Persist for Bash\n  %s\n\n' 'printf '\''%s\n'\'' '\''export PATH="$HOME/.local/bin:$PATH"'\'' >> "$HOME/.bashrc"'
    printf '  Persist for Zsh\n  %s\n\n' 'printf '\''%s\n'\'' '\''export PATH="$HOME/.local/bin:$PATH"'\'' >> "$HOME/.zshrc"'
    printf '  Persist for SSH login shells that read ~/.profile\n  %s\n\n' 'printf '\''%s\n'\'' '\''export PATH="$HOME/.local/bin:$PATH"'\'' >> "$HOME/.profile"'
}

case "$(uname -s):$(uname -m)" in
    Linux:x86_64) rust_target=x86_64-unknown-linux-musl ;;
    Linux:aarch64) rust_target=aarch64-unknown-linux-musl ;;
    *) fail 'Local installation supports Linux x64 and ARM64, including WSL.' ;;
esac

command -v go >/dev/null 2>&1 || fail 'Go 1.25.8 is required. Install it and retry.'
data_root=${XDG_DATA_HOME:-"$HOME/.local/share"}/my-toolbox
versions_root=$data_root/versions
current_file=$data_root/current.txt
wrapper_root=$HOME/.local/bin
wrapper=$wrapper_root/tb
current=
if [ -f "$current_file" ]; then
    IFS= read -r current < "$current_file"
fi
base_version=$(printf '%s\n' "$current" | sed -n 's/^\([0-9][0-9]*\.[0-9][0-9]*\.[0-9][0-9]*\).*$/\1/p')
if [ -z "$base_version" ] || [ "$base_version" = 0.0.0 ]; then
    # First install, or a 0.0.0 placeholder from an earlier offline install: base the local version on the latest release so version
    # comparisons are not made against a 0.0.0 placeholder.
    if resolve_latest_tag 2>/dev/null; then
        base_version=${release_tag#v}
    else
        tb_warn 'Could not resolve the latest release; using 0.0.0 as the local version base.'
        base_version=0.0.0
    fi
fi
version="$base_version-local.$(date -u +%Y%m%d%H%M%S)"
version_root=$versions_root/$version
[ ! -e "$version_root" ] || fail "Local version $version already exists. Retry after one second."
mkdir -p "$versions_root" "$wrapper_root"
stage=$(mktemp -d "$versions_root/.install-$version.XXXXXX")
activated=0
cleanup() {
    if [ "$activated" -eq 0 ] && [ -d "$stage" ]; then
        rm -rf -- "$stage"
    fi
}
trap cleanup EXIT HUP INT TERM

tb_info 'Checking the local source and bundled Markdown reader...'
mkdir -p "$stage/libexec"
reader=${TOOLBOX_READER:-}
if [ -z "$reader" ] && [ -n "$current" ] && [ -x "$versions_root/$current/libexec/tb-markdown-reader" ]; then
    reader=$versions_root/$current/libexec/tb-markdown-reader
fi
# Downloads the prebuilt reader from the latest release.
download_release_reader() {
    repository=MatheusFS-dev/my-toolbox
    case "$(uname -m)" in
        x86_64) archive=toolbox-linux-amd64.tar.gz ;;
        aarch64) archive=toolbox-linux-arm64.tar.gz ;;
        *) return 1 ;;
    esac
    resolve_latest_tag || return 1
    tb_info "Downloading $archive from release $release_tag..."
    download_root=$(mktemp -d)
    base_url=https://github.com/$repository/releases/download/$release_tag
    if curl -fsSL -o "$download_root/$archive" "$base_url/$archive" &&
        curl -fsSL -o "$download_root/$archive.sha256" "$base_url/$archive.sha256" &&
        tb_info 'Verifying the download checksum...' &&
        (cd "$download_root" && sha256sum -c "$archive.sha256" >/dev/null) &&
        tb_info 'Extracting the Markdown reader...' &&
        tar -xzf "$download_root/$archive" -C "$download_root" libexec/tb-markdown-reader &&
        [ -f "$download_root/libexec/tb-markdown-reader" ] && [ ! -L "$download_root/libexec/tb-markdown-reader" ] &&
        cp "$download_root/libexec/tb-markdown-reader" "$1" &&
        chmod 755 "$1"; then
        rm -rf -- "$download_root"
        return 0
    fi
    rm -rf -- "$download_root"
    return 1
}

if [ -n "$reader" ]; then
    cp "$reader" "$stage/libexec/tb-markdown-reader"
elif [ "${TOOLBOX_BUILD_READER:-}" != 1 ]; then
    tb_info 'No installed reader found. Using the prebuilt reader from the latest release (set TOOLBOX_BUILD_READER=1 to build from source).'
    download_release_reader "$stage/libexec/tb-markdown-reader" || fail 'Could not download the prebuilt Markdown reader. Set TOOLBOX_BUILD_READER=1 to build it from source instead.'
else
    command -v cargo >/dev/null 2>&1 || fail 'Cargo is required to build the bundled Markdown reader.'
    tb_info 'Building the bundled Markdown reader from source...'
    "$repo_root/tooling/reader/build-markdown-reader.sh" "$rust_target" "$stage" || fail 'Markdown reader build failed; the active version was not changed.'
fi
"$stage/libexec/tb-markdown-reader" --tb-self-check >/dev/null || fail 'Markdown reader self-check failed; the active version was not changed.'
cp "$repo_root/assets/reader/fork-markdown-reader/LICENSE" "$stage/libexec/tb-markdown-reader-LICENSE"

tb_info 'Building and staging the local toolbox...'
cp "$repo_root/assets/payload/commands.json" "$stage/commands.json"
cp -R "$repo_root/assets/payload/completions" "$stage/completions"
tar -C "$repo_root/assets/payload" --exclude='*/.git' --exclude='*/__pycache__' -cf - packages | tar -C "$stage" -xf -
tb_info 'Building the bundled local LLM application...'
(cd "$repo_root/assets/payload/packages/opencode_local_llm" && CGO_ENABLED=0 go build -trimpath -ldflags '-s -w' -o "$stage/libexec/tb-local-llm" ./cmd/tb-local-llm) || fail 'Local LLM application build failed; the active version was not changed.'
cp "$repo_root/assets/payload/packages/opencode_local_llm/src/models.json" "$stage/libexec/models.json"
printf '%s\n' "$version" > "$stage/version.txt"
(cd "$repo_root" && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$stage/tb" ./cmd/tb) || fail 'Go build failed; the active version was not changed.'
"$stage/tb" help >/dev/null || fail 'Local toolbox smoke test failed; the active version was not changed.'

tb_info 'Activating the local toolbox version...'
mv "$stage" "$version_root"
activated=1
if [ ! -e "$wrapper" ]; then
    cat > "$wrapper" <<'SH'
#!/bin/sh
set -eu
data_root="${XDG_DATA_HOME:-$HOME/.local/share}/my-toolbox"
IFS= read -r current < "$data_root/current.txt"
exec "$data_root/versions/$current/tb" "$@"
SH
    chmod 755 "$wrapper"
fi
candidate=$(mktemp "$data_root/.current.XXXXXX")
printf '%s\n' "$version" > "$candidate"
mv "$candidate" "$current_file"
show_path_guide
tb_success "Installed local toolbox $version. Run $wrapper version to verify it."
