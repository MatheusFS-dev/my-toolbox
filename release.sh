#!/bin/sh

# Interactively run or observe the release controller from the repository root.
set -eu

# shellcheck disable=SC1007
repository_root=$(CDPATH= cd -- "$(dirname "$0")" && pwd)
# shellcheck source=assets/payload/packages/scripts/lib/toolbox_output.sh
# shellcheck disable=SC1091
. "$repository_root/assets/payload/packages/scripts/lib/toolbox_output.sh"
# shellcheck source=tooling/release/release-version-lib.sh
# shellcheck disable=SC1091
. "$repository_root/tooling/release/release-version-lib.sh"

if [ "$#" -ne 0 ]; then
    tb_output_init release
    tb_error 'release.sh is interactive. Run it without arguments.'
    exit 2
fi

tb_output_init release
while :; do
    tb_menu 'Choose release action' \
        '1. Release current changes' \
        '2. Watch an existing release'
    if ! IFS= read -r release_action; then
        tb_error 'Release action input closed.'
        exit 1
    fi
    case "$release_action" in
        1)
            if ! tb_ask_required 'Release message (required)'; then
                tb_error 'Release message input closed.'
                exit 1
            fi
            release_message=$TB_ANSWER
            if ! version_report=$(sh "$repository_root/tooling/release/release.sh" --suggest-version); then
                exit 1
            fi
            IFS=' ' read -r suggested_version minimum_version <<EOF
$version_report
EOF
            while :; do
                tb_prompt "Release version (Enter for $suggested_version):"
                if ! IFS= read -r release_version; then
                    tb_error 'Release version input closed.'
                    exit 1
                fi
                [ -n "$release_version" ] || release_version=$suggested_version
                if ! release_version_valid "$release_version"; then
                    tb_warn 'Enter a version as X.Y.Z, such as 2.1.0.'
                    continue
                fi
                if ! release_version_ge "$release_version" "$minimum_version"; then
                    tb_warn "Version $release_version must be $minimum_version or higher (greater than the latest release)."
                    continue
                fi
                [ "$release_version" != "$suggested_version" ] || break
                tb_info "Version $release_version differs from the suggested $suggested_version."
                tb_info "This release will publish as $release_version."
                tb_info "The floor will change to $release_version, so the next release will be suggested as $(release_version_next "$release_version")."
                if ! tb_ask_yes_no 'Apply?' yes; then
                    tb_error 'Confirmation input closed.'
                    exit 1
                fi
                [ "$TB_ANSWER" != yes ] || break
            done
            exec sh "$repository_root/tooling/release/release.sh" --message "$release_message" --version "$release_version"
            ;;
        2)
            if ! tb_ask_required 'Commit SHA to watch (required)'; then
                tb_error 'Commit SHA input closed.'
                exit 1
            fi
            exec sh "$repository_root/tooling/release/release.sh" --watch "$TB_ANSWER"
            ;;
        *) tb_warn 'Choose 1 to release current changes or 2 to watch an existing release.' ;;
    esac
done
