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
            *) cp "$TB_TEST_BINARY" "$2" ;;
        esac
        exit 0
    fi
    shift
done
exit 1
SH
chmod 755 "$test_root/fake-tb" "$test_root/bin/go"
printf '%s\n' '1.9.4' > "$data_root/current.txt"
printf '#!/bin/sh\nexit 0\n' > "$data_root/versions/1.9.4/tb"
chmod 755 "$data_root/versions/1.9.4/tb"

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
    *) printf 'Unexpected fixture URL: %s\n' "$url" >&2; exit 1 ;;
esac
SH
chmod 755 "$test_root/curlbin/curl"

floor=$(tr -d '[:space:]' < "$repo_root/tooling/release/minimum-version")
HOME="$home_root" XDG_DATA_HOME="$test_root/data" PATH="$test_root/curlbin:$test_root/bin:$PATH" TB_TEST_BINARY="$test_root/fake-tb" "$repo_root/install-local.sh" > "$test_root/output"
version=$(cat "$data_root/current.txt")
# A local build is never numbered below tooling/release/minimum-version.
case "$version" in "$floor"-local.*) ;; *) printf 'Unexpected local version: %s\n' "$version" >&2; exit 1 ;; esac
test -x "$data_root/versions/$version/tb"
test -f "$data_root/versions/$version/commands.json"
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

fresh_home=$test_root/fresh-home
mkdir -p "$fresh_home"
HOME="$fresh_home" XDG_DATA_HOME="$test_root/fresh-data" PATH="$test_root/curlbin:$test_root/bin:$PATH" TB_TEST_BINARY="$test_root/fake-tb" "$repo_root/install-local.sh" > "$test_root/fresh-output"
fresh_version=$(cat "$test_root/fresh-data/my-toolbox/current.txt")
case "$fresh_version" in 9.9.9-local.*) ;; *) printf 'Unexpected fresh version: %s\n' "$fresh_version" >&2; exit 1 ;; esac
test "$(HOME="$fresh_home" XDG_DATA_HOME="$test_root/fresh-data" "$fresh_home/.local/bin/tb" version)" = "$fresh_version"
test "$(grep -c ' SUCCESS]' "$test_root/fresh-output")" -eq 1
grep -F 'If tb is not recognized, add it to PATH:' "$test_root/fresh-output" >/dev/null

# When the release lookup fails on a first install, the base is the minimum version.
offline_home=$test_root/offline-home
mkdir -p "$offline_home"
HOME="$offline_home" XDG_DATA_HOME="$test_root/offline-data" PATH="$test_root/curlbin:$test_root/bin:$PATH" FIXTURE_LOOKUP_FAIL=1 TB_TEST_BINARY="$test_root/fake-tb" "$repo_root/install-local.sh" > "$test_root/offline-output"
case "$(cat "$test_root/offline-data/my-toolbox/current.txt")" in "$floor"-local.*) ;; *) printf 'Offline fresh install did not use the minimum version\n' >&2; exit 1 ;; esac
grep -F "using $floor as the local version base" "$test_root/offline-output" >/dev/null
# An online install replaces a 0.0.0 placeholder base with the latest release.
printf '%s\n' '0.0.0-local.20200101000000' > "$test_root/offline-data/my-toolbox/current.txt"
HOME="$offline_home" XDG_DATA_HOME="$test_root/offline-data" PATH="$test_root/curlbin:$test_root/bin:$PATH" TB_TEST_BINARY="$test_root/fake-tb" "$repo_root/install-local.sh" > "$test_root/online-output"
case "$(cat "$test_root/offline-data/my-toolbox/current.txt")" in 9.9.9-local.*) ;; *) printf 'Placeholder 0.0.0 base was not replaced\n' >&2; exit 1 ;; esac

printf 'local installer Linux test passed\n'
