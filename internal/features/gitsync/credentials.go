package gitsync

import (
	"context"
	"errors"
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

// RememberMode selects where a token is kept after a sign-in.
type RememberMode string

const (
	RememberSecure    RememberMode = "secure"
	RememberPlaintext RememberMode = "plaintext"
	RememberSession   RememberMode = "session"
)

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

const credentialHelper = `!f() { test "$1" = get || exit 0; printf 'username=%s\npassword=%s\n' "$TB_GIT_SYNC_USERNAME" "$TB_GIT_SYNC_TOKEN"; }; f`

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
		"TB_GIT_SYNC_USERNAME="+username,
		"TB_GIT_SYNC_TOKEN="+credential.Token,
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

// RememberCredential stores a signed-in token according to the chosen mode.
//
// Args:
//   - ctx: Cancellation context.
//   - runner: Git process boundary with standard input.
//   - root: Repository root.
//   - remote: Remote the token belongs to.
//   - credential: Username and token.
//   - mode: Secure manager, plaintext store, or session only.
//
// Returns:
//   - error: Missing secure helper or Git failure. The token is never in the message.
func RememberCredential(ctx context.Context, runner InputGitRunner, root string, remote GitRemote, credential SessionCredential, mode RememberMode) error {
	if mode == RememberSession || mode == "" {
		return nil
	}
	parsed, err := url.Parse(remote.PushURL)
	if err != nil || parsed.Host == "" {
		return fmt.Errorf("remote %s has no web address to store credentials for", remote.Name)
	}
	switch mode {
	case RememberSecure:
		helper, helperErr := runner.Run(ctx, root, nil, "config", "--get", "credential.helper")
		if helperErr != nil || !secureCredentialHelper(helper) {
			return errors.New("no secure Git credential manager is configured; configure Git Credential Manager or libsecret, then rerun")
		}
	case RememberPlaintext:
		if _, configErr := runner.Run(ctx, root, nil, "config", "--global", "credential."+remote.PushURL+".helper", "store"); configErr != nil {
			return fmt.Errorf("configure plaintext credential storage: %w", configErr)
		}
	default:
		return fmt.Errorf("unknown credential mode %q", mode)
	}
	username := credential.Username
	if username == "" {
		username = "git"
	}
	input := "protocol=" + parsed.Scheme + "\nhost=" + parsed.Host + "\nusername=" + username + "\npassword=" + credential.Token + "\n\n"
	if _, approveErr := runner.RunInput(ctx, root, nil, input, "credential", "approve"); approveErr != nil {
		return fmt.Errorf("save credential: %s", strings.ReplaceAll(approveErr.Error(), credential.Token, "***"))
	}
	return nil
}
