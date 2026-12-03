#!/bin/sh
set -eu

# shellcheck disable=SC1007
repository_root=$(CDPATH= cd -- "$(dirname "$0")/../.." && pwd)
controller="$repository_root/tooling/release/release.sh"
wrapper="$repository_root/release.sh"
test_root=$(mktemp -d)
trap 'rm -rf "$test_root"' EXIT HUP INT TERM

mkdir -p "$test_root/bin"
command_log="$test_root/commands"
real_git=$(command -v git)
release_tags='v2.0.45\nv2.0.44'
floor_file="$test_root/repo/tooling/release/minimum-version"

cat > "$test_root/bin/git" <<'SH'
#!/bin/sh
set -eu
printf 'git %s\n' "$*" >> "$TB_RELEASE_TEST_LOG"
case "$1 ${2:-}" in
    'add '*) "$TB_RELEASE_TEST_REAL_GIT" -C "$TB_RELEASE_TEST_REPO" "$@" ;;
    'branch --show-current')
        if [ "${TB_RELEASE_TEST_SCENARIO:-success}" = non-main ]; then printf 'feature\n'; else printf 'main\n'; fi
        ;;
    'rev-parse HEAD') printf '%s\n' 0123456789012345678901234567890123456789 ;;
    'rev-parse origin/main')
        if [ "${TB_RELEASE_TEST_SCENARIO:-success}" = stale ]; then
            printf '%s\n' abcdefabcdefabcdefabcdefabcdefabcdefabcd
        else
            printf '%s\n' 0123456789012345678901234567890123456789
        fi
        ;;
    'config -f')
        case "$*" in
            *--get-regexp*) printf '%s\n' 'submodule.example.path fixture' ;;
            *) printf '%s\n' https://github.com/example/submodule.git ;;
        esac ;;
    'rev-parse :fixture') printf '%s\n' 1111111111111111111111111111111111111111 ;;
    '-C '*fixture)
        case "$*" in
            *'config --file'*) printf '%s\n' https://github.com/example/submodule.git ;;
            *'merge-base --is-ancestor'*) [ "${TB_RELEASE_TEST_SCENARIO:-success}" = submodule-published ] || exit 1 ;;
            *'push '*) [ "${TB_RELEASE_TEST_SCENARIO:-success}" != submodule-push-fails ] || exit 1 ;;
        esac
        ;;
    'config --get') printf '%s\n' https://github.com/example/toolbox.git ;;
    'diff --cached')
        [ "${TB_RELEASE_TEST_SCENARIO:-success}" != no-change ] || exit 0
        exit 1
        ;;
    *) : ;;
esac
SH

cat > "$test_root/bin/gh" <<'SH'
#!/bin/sh
set -eu
printf 'gh %s\n' "$*" >> "$TB_RELEASE_TEST_LOG"
scenario=${TB_RELEASE_TEST_SCENARIO:-success}
case "$1 ${2:-}" in
    'auth status') [ "$scenario" != unauthenticated ] || exit 1 ;;
    'api --paginate')
        case "$*" in
            *tag_name*) printf '%b\n' "${TB_RELEASE_TEST_TAGS:-}" ;;
            *) [ "$scenario" != already-released ] || printf '%s\n' 0123456789012345678901234567890123456789 ;;
        esac
        ;;
    'run list')
        case "$*" in
            *'workflow CI'*)
                [ "$scenario" != failed-ci ] || { printf '1\tcompleted\tfailure\n'; exit 0; }
                [ "$scenario" != null-run ] || { printf 'null\tnull\tnull\n'; exit 0; }
                [ "$scenario" != timeout ] || exit 0
                printf '1\tcompleted\tsuccess\n'
                ;;
            *'workflow Dispatch release'*)
                case "$scenario" in missing-dispatch|timeout) exit 0 ;; esac
                printf '2\tcompleted\tsuccess\n'
                ;;
            *'workflow release.yml'*)
                case "$scenario" in missing-release|timeout) exit 0 ;; esac
                printf '3\tcompleted\tsuccess\n'
                ;;
        esac
        ;;
    'run view')
        if [ "$scenario" = failed-ci ] && [ "$3" = 1 ]; then
            printf 'completed\tfailure\tunit\n'
        elif [ "$scenario" = skipped-reader ] && [ "$3" = 1 ]; then
            case "$*" in
                *'.conclusion != "skipped"'*) printf 'completed\tsuccess\t\n' ;;
                *) printf 'completed\tsuccess\tmarkdown-reader\n' ;;
            esac
        elif [ "$scenario" = in-progress ] && [ "$3" = 1 ]; then
            printf 'in_progress\t\t\n'
        else
            printf 'completed\tsuccess\t\n'
        fi
        ;;
esac
SH
chmod +x "$test_root/bin/git" "$test_root/bin/gh"

run_controller() {
    scenario=$1
    shift
    TB_RELEASE_TEST_LOG="$command_log" \
        TB_RELEASE_TEST_SCENARIO="$scenario" \
        TB_RELEASE_TEST_REPO="$test_root/repo" \
        TB_RELEASE_TEST_REAL_GIT="$real_git" \
        TB_RELEASE_TEST_TAGS="$release_tags" \
        TOOLBOX_RELEASE_FLOOR_FILE="$floor_file" \
        PATH="$test_root/bin:$PATH" \
        RELEASE_TIMEOUT_SECONDS=0 \
        RELEASE_SLEEP_SECONDS=0 \
        TB_OUTPUT_COLOR=never \
        sh "$controller" "$@" > "$test_root/stdout" 2> "$test_root/stderr"
    return $?
}

run_wrapper() {
    scenario=$1
    shift
    TB_RELEASE_TEST_LOG="$command_log" \
        TB_RELEASE_TEST_SCENARIO="$scenario" \
        TB_RELEASE_TEST_REPO="$test_root/repo" \
        TB_RELEASE_TEST_REAL_GIT="$real_git" \
        TB_RELEASE_TEST_TAGS="$release_tags" \
        TOOLBOX_RELEASE_FLOOR_FILE="$floor_file" \
        PATH="$test_root/bin:$PATH" \
        RELEASE_TIMEOUT_SECONDS=0 \
        RELEASE_SLEEP_SECONDS=0 \
        TB_OUTPUT_COLOR=never \
        sh "$wrapper" "$@" > "$test_root/stdout" 2> "$test_root/stderr"
    return $?
}

expect_status() {
    expected=$1
    shift
    set +e
    run_controller "$@"
    actual=$?
    set -e
    [ "$actual" -eq "$expected" ] || {
        printf 'Expected status %s, got %s for %s.\n' "$expected" "$actual" "$*" >&2
        cat "$test_root/stderr" >&2
        exit 1
    }
}

# shellcheck source=tooling/release/release-version-lib.sh
. "$repository_root/tooling/release/release-version-lib.sh"
for valid_version in 0.1.0 2.1.0 2.0.46 10.20.30; do
    release_version_valid "$valid_version" || {
        printf 'Valid version %s was rejected.\n' "$valid_version" >&2
        exit 1
    }
done
for invalid_version in '' 2.1 2.01.0 v2.1.0 2.1.0.0 2.1.x; do
    if release_version_valid "$invalid_version"; then
        printf 'Invalid version %s was accepted.\n' "$invalid_version" >&2
        exit 1
    fi
done
release_version_ge 2.0.10 2.0.9 || { printf 'ge 2.0.10 2.0.9 must pass.\n' >&2; exit 1; }
release_version_ge 2.0.9 2.0.9 || { printf 'ge 2.0.9 2.0.9 must pass.\n' >&2; exit 1; }
if release_version_ge 2.0.9 2.0.10; then
    printf 'ge 2.0.9 2.0.10 must fail.\n' >&2
    exit 1
fi
[ "$(release_version_next 2.1.0)" = 2.1.1 ] || { printf 'next 2.1.0 must be 2.1.1.\n' >&2; exit 1; }
[ "$(release_version_next 2.0.9)" = 2.0.10 ] || { printf 'next 2.0.9 must be 2.0.10.\n' >&2; exit 1; }
[ "$(cat "$repository_root/tooling/release/minimum-version")" = 2.0.0 ] || {
    printf 'Initial floor file must contain 2.0.0.\n' >&2
    exit 1
}

mkdir "$test_root/repo"
git -C "$test_root/repo" init -q
mkdir -p "$test_root/repo/tooling/release"
reset_floor() {
    printf '%s\n' "${1:-2.0.0}" > "$floor_file"
    git -C "$test_root/repo" add tooling/release/minimum-version
    git -C "$test_root/repo" -c user.name=test -c user.email=test@example.com \
        commit -q --no-gpg-sign -m floor -- tooling/release/minimum-version >/dev/null 2>&1 || :
    git -C "$test_root/repo" reset -q
}
reset_floor
printf 'new\n' > "$test_root/repo/new-file"
printf 'ignored\n' > "$test_root/repo/.gitignore"
printf 'ignored\n' > "$test_root/repo/ignored"
: > "$command_log"
expect_status 0 success --message 'release relocation'
git -C "$test_root/repo" diff --cached --name-only | grep -Fx 'new-file' >/dev/null
if git -C "$test_root/repo" diff --cached --name-only | grep -Fx 'ignored' >/dev/null; then
    printf 'Ignored file was staged.\n' >&2
    exit 1
fi
grep -F 'git commit -m release relocation' "$command_log" >/dev/null
grep -F 'push https://github.com/example/submodule.git 1111111111111111111111111111111111111111:refs/heads/main' "$command_log" >/dev/null
grep -F 'git push origin main' "$command_log" >/dev/null
grep -F 'SUCCESS] Released 0123456789012345678901234567890123456789.' "$test_root/stdout" >/dev/null

: > "$command_log"
expect_status 1 submodule-push-fails --message 'failed submodule push'
if grep -F 'git push origin main' "$command_log" >/dev/null; then
    printf 'Parent pushed after submodule failure.\n' >&2
    exit 1
fi

: > "$command_log"
set +e
printf '1\nchore: root release wrapper\n\n' | run_wrapper success
actual=$?
set -e
[ "$actual" -eq 0 ] || {
    printf 'Root release wrapper returned %s.\n' "$actual" >&2
    cat "$test_root/stdout" "$test_root/stderr" >&2
    exit 1
}
grep -F 'git commit -m chore: root release wrapper' "$command_log" >/dev/null
grep -F 'PROMPT] Choose release action' "$test_root/stdout" >/dev/null
grep -F 'PROMPT] Release message (required):' "$test_root/stdout" >/dev/null
grep -F 'PROMPT] Release version (Enter for 2.0.46):' "$test_root/stdout" >/dev/null
[ "$(cat "$floor_file")" = 2.0.0 ] || {
    printf 'Accepting the suggestion changed the floor file.\n' >&2
    exit 1
}

: > "$command_log"
set +e
printf '2\n0123456789012345678901234567890123456789\n' | run_wrapper success
actual=$?
set -e
[ "$actual" -eq 0 ] || {
    printf 'Root watch wrapper returned %s.\n' "$actual" >&2
    exit 1
}
if grep -E 'git (add|commit|push)' "$command_log" >/dev/null; then
    printf 'Interactive watch mode changed repository state.\n' >&2
    exit 1
fi
grep -F 'PROMPT] Commit SHA to watch (required):' "$test_root/stdout" >/dev/null

: > "$command_log"
expect_status 3 no-change --message 'nothing to release'
grep -F 'push https://github.com/example/submodule.git 1111111111111111111111111111111111111111:refs/heads/main' "$command_log" >/dev/null
if grep -F 'git push origin main' "$command_log" >/dev/null; then
    printf 'Parent pushed without changes.\n' >&2
    exit 1
fi
: > "$command_log"
expect_status 0 submodule-published --message 'already published'
if grep -F 'push https://github.com/example/submodule.git' "$command_log" >/dev/null; then
    printf 'Already published submodule was pushed again.\n' >&2
    exit 1
fi
expect_status 1 non-main --message 'wrong branch'
expect_status 1 stale --message 'stale branch'
expect_status 1 unauthenticated --message 'no auth'
expect_status 1 unauthenticated --watch 0123456789012345678901234567890123456789
expect_status 1 failed-ci --message 'bad CI'
expect_status 0 skipped-reader --watch 0123456789012345678901234567890123456789
expect_status 2 missing-dispatch --message 'missing chained workflow'
expect_status 2 timeout --message 'timed out'
expect_status 2 null-run --message 'wait for started CI'
expect_status 2 in-progress --message 'wait for active CI'
expect_status 0 already-released --watch 0123456789012345678901234567890123456789
grep -F 'already has a release' "$test_root/stdout" >/dev/null

: > "$command_log"
expect_status 0 success --watch 0123456789012345678901234567890123456789
if grep -E 'git (add|commit|push)' "$command_log" >/dev/null; then
    printf 'Watch-only mode changed repository state.\n' >&2
    exit 1
fi

expect_status 0 success --json --watch 0123456789012345678901234567890123456789
grep -Fx '{"result":"released","sha":"0123456789012345678901234567890123456789"}' "$test_root/stdout" >/dev/null
[ ! -s "$test_root/stderr" ] || grep -F 'release INFO]' "$test_root/stderr" >/dev/null

expect_floor() {
    [ "$(cat "$floor_file")" = "$1" ] || {
        printf 'Floor file is %s, expected %s.\n' "$(cat "$floor_file")" "$1" >&2
        exit 1
    }
}
floor_staged() {
    git -C "$test_root/repo" diff --cached --name-only | grep -Fx 'tooling/release/minimum-version' >/dev/null
}

reset_floor
expect_status 0 success --suggest-version
[ "$(cat "$test_root/stdout")" = '2.0.46 2.0.46' ] || {
    printf 'Suggestion was %s, expected 2.0.46 2.0.46.\n' "$(cat "$test_root/stdout")" >&2
    exit 1
}
reset_floor 3.0.0
expect_status 0 success --suggest-version
[ "$(cat "$test_root/stdout")" = '3.0.0 2.0.46' ] || {
    printf 'Pending floor suggestion was %s, expected 3.0.0 2.0.46.\n' "$(cat "$test_root/stdout")" >&2
    exit 1
}
expect_status 1 unauthenticated --suggest-version
expect_status 1 success --suggest-version --message 'conflict'

reset_floor
expect_status 0 success --message 'custom version' --version 2.1.0
expect_floor 2.1.0
floor_staged || { printf 'Floor file was not staged.\n' >&2; exit 1; }

reset_floor
expect_status 0 success --message 'suggested version' --version 2.0.46
expect_floor 2.0.0
if floor_staged; then
    printf 'Floor file was staged for the suggested version.\n' >&2
    exit 1
fi

reset_floor 3.0.0
expect_status 0 success --message 'lower than pending floor' --version 2.0.46
expect_floor 2.0.46

for bad_version in 2.0.45 2.0.44 2.1 2.01.0 v2.1.0; do
    reset_floor
    : > "$command_log"
    expect_status 1 success --message 'bad version' --version "$bad_version"
    if grep -F 'git push origin main' "$command_log" >/dev/null || floor_staged; then
        printf 'Bad version %s changed repository state.\n' "$bad_version" >&2
        exit 1
    fi
    expect_floor 2.0.0
done
expect_status 1 success --version 2.1.0

reset_floor
: > "$command_log"
set +e
printf '1\nchore: custom wrapper\n2.0.44\n2.1\n2.1.0\nn\n2.1.0\ny\n' | run_wrapper success
actual=$?
set -e
[ "$actual" -eq 0 ] || {
    printf 'Custom version wrapper returned %s.\n' "$actual" >&2
    cat "$test_root/stdout" "$test_root/stderr" >&2
    exit 1
}
grep -F 'WARN] Version 2.0.44 must be 2.0.46 or higher' "$test_root/stdout" >/dev/null
grep -F 'WARN] Enter a version as X.Y.Z, such as 2.1.0.' "$test_root/stdout" >/dev/null
grep -F 'INFO] Version 2.1.0 differs from the suggested 2.0.46.' "$test_root/stdout" >/dev/null
grep -F 'INFO] This release will publish as 2.1.0.' "$test_root/stdout" >/dev/null
grep -F 'INFO] The floor will change to 2.1.0, so the next release will be suggested as 2.1.1.' "$test_root/stdout" >/dev/null
[ "$(grep -c 'PROMPT] Apply? \[Y/n\] (default: Y):' "$test_root/stdout")" -eq 2 ] || {
    printf 'Expected two confirmation prompts.\n' >&2
    exit 1
}
expect_floor 2.1.0
grep -F 'git commit -m chore: custom wrapper' "$command_log" >/dev/null

reset_floor
set +e
printf '1\nchore: typed suggestion\n2.0.46\n' | run_wrapper success
actual=$?
set -e
[ "$actual" -eq 0 ] || { printf 'Typed suggestion wrapper returned %s.\n' "$actual" >&2; exit 1; }
if grep -F 'Apply?' "$test_root/stdout" >/dev/null; then
    printf 'Typing the suggested version asked for confirmation.\n' >&2
    exit 1
fi
expect_floor 2.0.0

reset_floor
set +e
printf '1\nchore: closed input\n' | run_wrapper success
actual=$?
set -e
[ "$actual" -eq 1 ] || { printf 'Closed version input returned %s, expected 1.\n' "$actual" >&2; exit 1; }
grep -F 'ERROR] Release version input closed.' "$test_root/stdout" >/dev/null

printf 'release controller tests passed\n'
