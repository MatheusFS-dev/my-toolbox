#!/bin/sh

# Shared release version helpers. Source this file, do not execute it.

# Succeeds when $1 is a canonical X.Y.Z version without leading zeros.
release_version_valid() {
    printf '%s\n' "$1" | grep -Eq '^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
}

# Succeeds when version $1 is numerically greater than or equal to $2.
release_version_ge() {
    [ "$(printf '%s\n%s\n' "$1" "$2" | sort -t. -k1,1n -k2,2n -k3,3n | tail -n 1)" = "$1" ]
}

# Prints $1 with the patch component increased by one.
release_version_next() {
    IFS=. read -r release_major release_minor release_patch <<EOV
$1
EOV
    printf '%s.%s.%s\n' "$release_major" "$release_minor" "$((release_patch + 1))"
}
