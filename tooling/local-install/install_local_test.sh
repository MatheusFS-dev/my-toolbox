#!/bin/sh
set -eu

repo_root=$(CDPATH='' cd -- "$(dirname "$0")/../.." && pwd)
test_root=$(mktemp -d)
trap 'rm -rf "$test_root"' EXIT HUP INT TERM
home_root=$test_root/home
data_root=$test_root/data/my-toolbox
mkdir -p "$home_root" "$data_root/versions/1.9.4" "$test_root/bin"
cat > "$test_root/fake-tb" <<'SH'
#!/bin/sh
case "$1" in
    help) exit 0 ;;
    version) cat "$(dirname "$0")/version.txt" ;;
    *) exit 1 ;;
esac
SH
cat > "$test_root/bin/go" <<'SH'
#!/bin/sh
while [ "$#" -gt 0 ]; do
    if [ "$1" = -o ]; then
        case "$*" in
            *tb-local-llm*) cp "$TB_TEST_LLM_BINARY" "$2" ;;
            *) cp "$TB_TEST_BINARY" "$2" ;;
        esac
        exit 0
    fi
    shift
done
exit 1
SH
chmod 755 "$test_root/fake-tb" "$test_root/bin/go"
printf '#!/bin/sh\nexit 0\n' > "$test_root/fake-local-llm"
chmod 755 "$test_root/fake-local-llm"
printf '%s\n' '1.9.4' > "$data_root/current.txt"
# The fixture must evaluate its own first argument.
# shellcheck disable=SC2016
printf '#!/bin/sh\n[ "$1" = --tb-self-check ]\n' > "$test_root/reader"
chmod 755 "$test_root/reader"
printf '#!/bin/sh\nexit 0\n' > "$data_root/versions/1.9.4/tb"
chmod 755 "$data_root/versions/1.9.4/tb"

HOME="$home_root" XDG_DATA_HOME="$test_root/data" PATH="$test_root/bin:$PATH" TB_TEST_BINARY="$test_root/fake-tb" TB_TEST_LLM_BINARY="$test_root/fake-local-llm" TOOLBOX_READER="$test_root/reader" "$repo_root/install-local.sh" > "$test_root/output"
version=$(cat "$data_root/current.txt")
case "$version" in 1.9.4-local.*) ;; *) printf 'Unexpected local version: %s\n' "$version" >&2; exit 1 ;; esac
test -x "$data_root/versions/$version/tb"
test -f "$data_root/versions/$version/commands.json"
test -x "$data_root/versions/$version/libexec/tb-local-llm"
test -f "$data_root/versions/$version/libexec/models.json"
test -f "$data_root/versions/$version/packages/toolbox_output.py"
test -x "$home_root/.local/bin/tb"
test "$(HOME="$home_root" XDG_DATA_HOME="$test_root/data" "$home_root/.local/bin/tb" version)" = "$version"
test "$(grep -c ' SUCCESS]' "$test_root/output")" -eq 1
# shellcheck disable=SC2016
grep -F '  export PATH="$HOME/.local/bin:$PATH"' "$test_root/output" >/dev/null
# The guide must print literal shell variables for the user to copy.
# shellcheck disable=SC2016
for guidance in 'If tb is not recognized, add it to PATH:' 'export PATH="$HOME/.local/bin:$PATH"' '>> "$HOME/.bashrc"' '>> "$HOME/.zshrc"' '>> "$HOME/.profile"'; do
    grep -F "$guidance" "$test_root/output" >/dev/null
done

# The fake curl serves the release redirect only; the REST API always fails.
mkdir -p "$test_root/curlbin"
cat > "$test_root/curlbin/curl" <<'SH'
#!/bin/sh
set -eu
output=
url=
while [ "$#" -gt 0 ]; do
    case "$1" in
        -o) output=$2; shift 2 ;;
        -w) shift 2 ;;
        -*) shift ;;
        *) url=$1; shift ;;
    esac
done
case "$url" in
    *api.github.com*) printf 'API rate limit exceeded\n' >&2; exit 22 ;;
    */releases/latest) [ -z "${FIXTURE_LOOKUP_FAIL:-}" ] || exit 22; printf 'https://github.com/MatheusFS-dev/my-toolbox/releases/tag/v9.9.9' ;;
    */releases/download/v9.9.9/*.sha256) cp "$FIXTURE_RELEASE/${url##*/}.${FIXTURE_CHECKSUM:-good}" "$output" ;;
    */releases/download/v9.9.9/*) cp "$FIXTURE_RELEASE/${url##*/}" "$output" ;;
    *) printf 'Unexpected fixture URL: %s\n' "$url" >&2; exit 1 ;;
esac
SH
chmod 755 "$test_root/curlbin/curl"

fresh_home=$test_root/fresh-home
mkdir -p "$fresh_home"
HOME="$fresh_home" XDG_DATA_HOME="$test_root/fresh-data" PATH="$test_root/curlbin:$test_root/bin:$PATH" TB_TEST_BINARY="$test_root/fake-tb" TB_TEST_LLM_BINARY="$test_root/fake-local-llm" TOOLBOX_READER="$test_root/reader" "$repo_root/install-local.sh" > "$test_root/fresh-output"
fresh_version=$(cat "$test_root/fresh-data/my-toolbox/current.txt")
case "$fresh_version" in 9.9.9-local.*) ;; *) printf 'Unexpected fresh version: %s\n' "$fresh_version" >&2; exit 1 ;; esac
test "$(HOME="$fresh_home" XDG_DATA_HOME="$test_root/fresh-data" "$fresh_home/.local/bin/tb" version)" = "$fresh_version"
test "$(grep -c ' SUCCESS]' "$test_root/fresh-output")" -eq 1
grep -F 'If tb is not recognized, add it to PATH:' "$test_root/fresh-output" >/dev/null

# When the release lookup fails on a first install, the base falls back to 0.0.0 with a warning.
offline_home=$test_root/offline-home
mkdir -p "$offline_home"
HOME="$offline_home" XDG_DATA_HOME="$test_root/offline-data" PATH="$test_root/curlbin:$test_root/bin:$PATH" FIXTURE_LOOKUP_FAIL=1 TB_TEST_BINARY="$test_root/fake-tb" TB_TEST_LLM_BINARY="$test_root/fake-local-llm" TOOLBOX_READER="$test_root/reader" "$repo_root/install-local.sh" > "$test_root/offline-output"
case "$(cat "$test_root/offline-data/my-toolbox/current.txt")" in 0.0.0-local.*) ;; *) printf 'Offline fresh install did not fall back to 0.0.0\n' >&2; exit 1 ;; esac
grep -F 'using 0.0.0 as the local version base' "$test_root/offline-output" >/dev/null
# A later online install replaces the 0.0.0 placeholder base with the latest release.
HOME="$offline_home" XDG_DATA_HOME="$test_root/offline-data" PATH="$test_root/curlbin:$test_root/bin:$PATH" TB_TEST_BINARY="$test_root/fake-tb" TB_TEST_LLM_BINARY="$test_root/fake-local-llm" TOOLBOX_READER="$test_root/reader" "$repo_root/install-local.sh" > "$test_root/online-output"
case "$(cat "$test_root/offline-data/my-toolbox/current.txt")" in 9.9.9-local.*) ;; *) printf 'Placeholder 0.0.0 base was not replaced\n' >&2; exit 1 ;; esac

# Without an installed reader the installer downloads the prebuilt one from the
# latest release, resolving the tag from the web redirect, never the REST API.
case "$(uname -m)" in
    x86_64) release_archive=toolbox-linux-amd64.tar.gz ;;
    aarch64) release_archive=toolbox-linux-arm64.tar.gz ;;
    *) printf 'local installer download test supports x86_64 and aarch64 only\n'; exit 0 ;;
esac
release_root=$test_root/release
mkdir -p "$release_root/payload/libexec"
cp "$test_root/reader" "$release_root/payload/libexec/tb-markdown-reader"
tar -C "$release_root/payload" -czf "$release_root/$release_archive" libexec
(cd "$release_root" && sha256sum "$release_archive" > "$release_archive.sha256")
cp "$release_root/$release_archive.sha256" "$release_root/$release_archive.sha256.good"
printf '%s  %s\n' "$(printf '0%.0s' $(seq 1 64))" "$release_archive" > "$release_root/$release_archive.sha256.bad"
download_home=$test_root/download-home
mkdir -p "$download_home"
HOME="$download_home" XDG_DATA_HOME="$test_root/download-data" PATH="$test_root/curlbin:$test_root/bin:$PATH" FIXTURE_RELEASE="$release_root" TB_TEST_BINARY="$test_root/fake-tb" TB_TEST_LLM_BINARY="$test_root/fake-local-llm" "$repo_root/install-local.sh" > "$test_root/download-output"
download_version=$(cat "$test_root/download-data/my-toolbox/current.txt")
test -x "$test_root/download-data/my-toolbox/versions/$download_version/libexec/tb-markdown-reader"
grep -F 'Downloading toolbox-linux-' "$test_root/download-output" >/dev/null
grep -F 'release v9.9.9' "$test_root/download-output" >/dev/null
test "$(grep -c ' SUCCESS]' "$test_root/download-output")" -eq 1

bad_home=$test_root/bad-home
mkdir -p "$bad_home"
if HOME="$bad_home" XDG_DATA_HOME="$test_root/bad-data" PATH="$test_root/curlbin:$test_root/bin:$PATH" FIXTURE_RELEASE="$release_root" FIXTURE_CHECKSUM=bad TB_TEST_BINARY="$test_root/fake-tb" TB_TEST_LLM_BINARY="$test_root/fake-local-llm" "$repo_root/install-local.sh" > "$test_root/bad-output" 2>&1; then
    printf 'Checksum mismatch did not fail the local installer\n' >&2
    exit 1
fi
grep -F 'Could not download the prebuilt Markdown reader' "$test_root/bad-output" >/dev/null
grep -F 'TOOLBOX_BUILD_READER=1' "$test_root/bad-output" >/dev/null
test ! -e "$test_root/bad-data/my-toolbox/current.txt"
test -z "$(find "$test_root/bad-data/my-toolbox/versions" -mindepth 1 -maxdepth 1 2>/dev/null)"
printf 'local installer Linux test passed\n'
