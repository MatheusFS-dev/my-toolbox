// Package semver reads the canonical three-part versions of toolbox releases.
package semver

import (
	"fmt"
	"strconv"
	"strings"
)

// Compare compares two canonical three-part numeric versions.
//
// Args:
//   - candidate: Candidate release version without a leading v.
//   - current: Installed version without a leading v.
//
// Returns:
//   - int: -1 when candidate is older, 0 when equal, or 1 when newer.
//   - error: Invalid candidate or installed version syntax.
func Compare(candidate, current string) (int, error) {
	candidateParts, err := Parse(candidate)
	if err != nil {
		return 0, fmt.Errorf("invalid release version %q: %w", candidate, err)
	}
	currentParts, err := Parse(current)
	if err != nil {
		return 0, fmt.Errorf("invalid installed version %q: %w", current, err)
	}
	for index := range candidateParts {
		if candidateParts[index] < currentParts[index] {
			return -1, nil
		}
		if candidateParts[index] > currentParts[index] {
			return 1, nil
		}
	}
	return 0, nil
}

// Parse validates and parses a canonical three-part numeric version.
//
// Args:
//   - version: Version in major.minor.patch form with no leading zeroes.
//
// Returns:
//   - [3]int: Parsed major, minor, and patch components.
//   - error: Wrong component count, non-numeric content, or non-canonical zero padding.
func Parse(version string) ([3]int, error) {
	parts := strings.Split(version, ".")
	if len(parts) != 3 {
		return [3]int{}, fmt.Errorf("expected three numeric components")
	}
	var values [3]int
	for index, part := range parts {
		if part == "" || (len(part) > 1 && part[0] == '0') {
			return [3]int{}, fmt.Errorf("component %q is not canonical", part)
		}
		value, err := strconv.Atoi(part)
		if err != nil || value < 0 {
			return [3]int{}, fmt.Errorf("component %q is not numeric", part)
		}
		values[index] = value
	}
	return values, nil
}
