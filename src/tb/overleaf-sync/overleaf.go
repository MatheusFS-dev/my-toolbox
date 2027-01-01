package overleafsync

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

const overleafGitHost = "git.overleaf.com"

var (
	overleafProjectPattern = regexp.MustCompile(`^[A-Za-z0-9]+$`)
	overleafSharePattern   = regexp.MustCompile(`^[0-9]+[a-z]+$`)
	remoteNamePattern      = regexp.MustCompile(`^[A-Za-z0-9._][A-Za-z0-9._-]*$`)
)

// OverleafProjectID extracts the project identifier from an Overleaf Git URL.
//
// Args:
//   - rawURL: Remote URL as configured in Git.
//
// Returns:
//   - string: Project identifier.
//   - bool: True when the host is git.overleaf.com and the path has exactly one segment.
func OverleafProjectID(rawURL string) (string, bool) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || !strings.EqualFold(parsed.Hostname(), overleafGitHost) {
		return "", false
	}
	segment := strings.Trim(parsed.Path, "/")
	if segment == "" || strings.Contains(segment, "/") || !overleafProjectPattern.MatchString(segment) {
		return "", false
	}
	return segment, true
}

// OverleafProjectPage returns the browser address of a project.
func OverleafProjectPage(projectID string) string {
	return "https://www.overleaf.com/project/" + projectID
}

// pastedAddress strips quotes and a surrounding git clone command from pasted
// text and adds the https scheme when none was typed.
func pastedAddress(raw string) string {
	fields := strings.Fields(raw)
	if len(fields) >= 2 && fields[0] == "git" && fields[1] == "clone" {
		fields = fields[2:]
		for len(fields) > 0 && strings.HasPrefix(fields[0], "-") {
			fields = fields[1:]
		}
		if len(fields) > 1 {
			// The rest is the folder argument of the command.
			fields = fields[:1]
		}
	}
	address := strings.Trim(strings.Join(fields, " "), `"'`)
	if address != "" && !strings.Contains(address, "://") {
		address = "https://" + address
	}
	return address
}

// NormalizeOverleafLink validates pasted text and converts it to a Git link.
//
// It accepts the git clone command and the link shown by Overleaf, with or
// without the git user name, and project page addresses.
//
// Args:
//   - raw: Text pasted by the user.
//
// Returns:
//   - string: Canonical Git link, https://git.overleaf.com/<project-id>.
//   - bool: True when a project page address was converted.
//   - error: Message safe to show to the user.
func NormalizeOverleafLink(raw string) (string, bool, error) {
	invalid := errors.New("Enter the Overleaf Git link or the project address, like https://git.overleaf.com/<project-id>.")
	parsed, err := url.Parse(pastedAddress(raw))
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return "", false, invalid
	}
	if parsed.User != nil {
		// Overleaf shows https://git@git.overleaf.com/<id>, where git is only the user name.
		if _, hasPassword := parsed.User.Password(); hasPassword || parsed.User.Username() != "git" {
			return "", false, errors.New("The link must not contain a token. Paste the token in its own field.")
		}
	}
	host := strings.ToLower(parsed.Hostname())
	segments := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if host == overleafGitHost {
		if len(segments) == 1 && overleafProjectPattern.MatchString(segments[0]) {
			return "https://" + overleafGitHost + "/" + segments[0], false, nil
		}
		return "", false, invalid
	}
	if host != "overleaf.com" && !strings.HasSuffix(host, ".overleaf.com") {
		return "", false, invalid
	}
	switch {
	case len(segments) == 2 && segments[0] == "project" && overleafProjectPattern.MatchString(segments[1]):
		return "https://" + overleafGitHost + "/" + segments[1], true, nil
	case len(segments) == 2 && segments[0] == "read", len(segments) == 1 && overleafSharePattern.MatchString(segments[0]):
		return "", false, errors.New("Share links do not work with Git. Open the project and copy its address or its Git link.")
	}
	return "", false, invalid
}

// ValidateRemoteName checks a new remote name against Git naming and existing remotes.
func ValidateRemoteName(name string, existing []GitRemote) error {
	if !remoteNamePattern.MatchString(name) {
		return errors.New("Use letters, digits, '.', '_' or '-' for the remote name.")
	}
	for _, remote := range existing {
		if remote.Name == name {
			return fmt.Errorf("A remote named %s already exists.", name)
		}
	}
	return nil
}

// ConnectRemote adds one remote to the repository.
//
// Args:
//   - ctx: Cancellation context.
//   - runner: Git process boundary.
//   - root: Repository root.
//   - name: Validated remote name.
//   - link: Normalized remote URL.
//
// Returns:
//   - error: Git failure.
func ConnectRemote(ctx context.Context, runner GitRunner, root, name, link string) error {
	if _, err := runner.Run(ctx, root, nil, "remote", "add", name, link); err != nil {
		return fmt.Errorf("add remote %s: %w", name, err)
	}
	return nil
}

// RemotePair is the repository remote and the Overleaf remote shown by default.
type RemotePair struct {
	Repository    GitRemote
	Overleaf      GitRemote
	HasRepository bool
	HasOverleaf   bool
}

// PairRemotes picks the Overleaf remote and the repository remote it syncs with.
//
// The Overleaf remote is the first remote by name with an Overleaf project ID.
// The repository remote is origin when origin is not Overleaf, otherwise the
// first other remote by name.
func PairRemotes(remotes []GitRemote) RemotePair {
	sorted := append([]GitRemote(nil), remotes...)
	sort.Slice(sorted, func(left, right int) bool { return sorted[left].Name < sorted[right].Name })
	pair := RemotePair{}
	for _, remote := range sorted {
		if _, ok := OverleafProjectID(remote.ConfiguredURL); ok {
			pair.Overleaf, pair.HasOverleaf = remote, true
			break
		}
	}
	for _, remote := range sorted {
		if pair.HasOverleaf && remote.Name == pair.Overleaf.Name {
			continue
		}
		if remote.Name == "origin" {
			pair.Repository, pair.HasRepository = remote, true
			break
		}
		if !pair.HasRepository {
			if _, ok := OverleafProjectID(remote.ConfiguredURL); !ok {
				pair.Repository, pair.HasRepository = remote, true
			}
		}
	}
	return pair
}
