package overleafsync

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// InputGitRunner runs Git with standard input for credential commands.
type InputGitRunner interface {
	GitRunner
	RunInput(ctx context.Context, directory string, environment []string, input string, arguments ...string) (string, error)
}

// SessionCredential is a username and token held only in memory.
type SessionCredential struct {
	Username string
	Token    string
}

// AuthRequiredError reports a remote that needs a token.
type AuthRequiredError struct {
	Remote string
	// Rejected is true when a token was supplied and the remote refused it.
	Rejected bool
}

// Error implements error.
func (err *AuthRequiredError) Error() string {
	if err.Rejected {
		return fmt.Sprintf("%s rejected the token. Check that it is a Git authentication token and try again.", err.Remote)
	}
	return fmt.Sprintf("%s needs a Git authentication token.", err.Remote)
}

const credentialHelper = `!f() { test "$1" = get || exit 0; printf 'username=%s\npassword=%s\n' "$TB_OVERLEAF_SYNC_USERNAME" "$TB_OVERLEAF_SYNC_TOKEN"; }; f`

// CredentialEnvironment builds the Git process environment for one remote.
//
// It always disables terminal prompts. With a token it also installs a one-shot
// credential helper that replaces every configured helper for the remote host
// and reads the token from the process environment, so the token never appears
// in a command line.
//
// Args:
//   - remoteURL: Remote URL used to scope the helper.
//   - credential: Session credential, possibly empty.
//
// Returns:
//   - []string: Environment entries to append to the process environment.
func CredentialEnvironment(remoteURL string, credential SessionCredential) []string {
	environment := []string{"GIT_TERMINAL_PROMPT=0"}
	if credential.Token == "" {
		return environment
	}
	parsed, err := url.Parse(remoteURL)
	if err != nil || parsed.Host == "" {
		return environment
	}
	key := "credential." + parsed.Scheme + "://" + parsed.Host + ".helper"
	username := credential.Username
	if username == "" {
		username = "git"
	}
	return append(environment,
		"GIT_CONFIG_COUNT=2",
		"GIT_CONFIG_KEY_0="+key, "GIT_CONFIG_VALUE_0=",
		"GIT_CONFIG_KEY_1="+key, "GIT_CONFIG_VALUE_1="+credentialHelper,
		"TB_OVERLEAF_SYNC_USERNAME="+username,
		"TB_OVERLEAF_SYNC_TOKEN="+credential.Token,
	)
}

// IsAuthenticationFailure reports whether Git output means the remote rejected or lacked credentials.
func IsAuthenticationFailure(output string) bool {
	text := strings.ToLower(output)
	for _, marker := range []string{
		"authentication failed",
		"could not read username",
		"could not read password",
		"terminal prompts disabled",
		"returned error: 401",
		"returned error: 403",
		"invalid credentials",
	} {
		if strings.Contains(text, marker) {
			return true
		}
	}
	return false
}
