package overleafsync

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	terminaloutput "github.com/MatheusFS-dev/my-toolbox/internal/output"
	"github.com/charmbracelet/x/term"
)

// terminalTokens returns the token store for runners that accept standard input.
func terminalTokens(runner GitRunner) *TokenStore {
	if input, ok := runner.(InputGitRunner); ok {
		return NewTokenStore(input)
	}
	return nil
}

// ask prints a required prompt and repeats it until something is typed.
func ask(reader *bufio.Reader, messages *terminaloutput.ToolOutput, prompt string) (string, error) {
	for {
		if err := messages.Prompt(prompt + " (required):"); err != nil {
			return "", err
		}
		line, err := reader.ReadString('\n')
		if value := strings.TrimSpace(line); value != "" {
			return value, nil
		}
		if err != nil {
			return "", fmt.Errorf("input ended before a value was entered")
		}
		if err := messages.Warn("A value is required."); err != nil {
			return "", err
		}
	}
}

// askToken reads a token without echoing it on a real terminal.
func askToken(reader *bufio.Reader, input io.Reader, messages *terminaloutput.ToolOutput) (SessionCredential, error) {
	if file, ok := input.(interface{ Fd() uintptr }); ok && term.IsTerminal(file.Fd()) && reader.Buffered() == 0 {
		if err := messages.Prompt("Git authentication token (hidden, required):"); err != nil {
			return SessionCredential{}, err
		}
		secret, err := term.ReadPassword(file.Fd())
		if err != nil {
			return SessionCredential{}, err
		}
		if token := strings.TrimSpace(string(secret)); token != "" {
			return SessionCredential{Username: "git", Token: token}, nil
		}
	}
	token, err := ask(reader, messages, "Git authentication token")
	return SessionCredential{Username: "git", Token: token}, err
}

// fetchWithToken fetches with the remembered token and asks once when it is
// missing or refused. An accepted token is saved without further questions.
func fetchWithToken(ctx context.Context, runner GitRunner, store *TokenStore, repository GitRepository, remote GitRemote, reader *bufio.Reader, input io.Reader, messages *terminaloutput.ToolOutput) ([]GitBranch, []string, error) {
	var saved SessionCredential
	if store != nil {
		saved, _ = store.Lookup(remote.PushURL)
	}
	environment := CredentialEnvironment(remote.PushURL, saved)
	branches, err := fetchRemoteBranches(ctx, runner, repository, remote, environment)
	if _, _, web := webHost(remote.PushURL); err == nil || !web || store == nil || !IsAuthenticationFailure(err.Error()) {
		return branches, environment, err
	}
	credential, askErr := askToken(reader, input, messages)
	if askErr != nil {
		return nil, nil, askErr
	}
	environment = CredentialEnvironment(remote.PushURL, credential)
	branches, err = fetchRemoteBranches(ctx, runner, repository, remote, environment)
	if err != nil {
		return nil, nil, errors.New(strings.ReplaceAll(err.Error(), credential.Token, "***"))
	}
	return branches, environment, store.Save(ctx, repository.Root, remote.PushURL, credential)
}

func runImportWizard(ctx context.Context, runner GitRunner, store *TokenStore, directory string, reader *bufio.Reader, input io.Reader, messages *terminaloutput.ToolOutput) error {
	link, err := ask(reader, messages, "Overleaf Git link")
	if err != nil {
		return err
	}
	normalized, _, err := NormalizeOverleafLink(link)
	if err != nil {
		return err
	}
	typed, err := ask(reader, messages, "Folder for the project")
	if err != nil {
		return err
	}
	path, err := ResolveImportPath(directory, typed)
	if err != nil {
		return err
	}
	var credential SessionCredential
	if store != nil {
		credential, _ = store.Lookup(normalized)
	}
	if err := messages.Info(fmt.Sprintf("Importing the Overleaf project into %s...", path)); err != nil {
		return err
	}
	err = ImportOverleaf(ctx, runner, normalized, path, CredentialEnvironment(normalized, credential))
	entered := false
	if err != nil && IsAuthenticationFailure(err.Error()) {
		if credential, err = askToken(reader, input, messages); err != nil {
			return err
		}
		entered = true
		err = ImportOverleaf(ctx, runner, normalized, path, CredentialEnvironment(normalized, credential))
	}
	if err != nil {
		if credential.Token != "" {
			return errors.New(strings.ReplaceAll(err.Error(), credential.Token, "***"))
		}
		return err
	}
	if entered && store != nil {
		if err := store.Save(ctx, path, normalized, credential); err != nil {
			return err
		}
	}
	return messages.Success("Imported the project into " + path + ".")
}

func runForgetWizard(ctx context.Context, store *TokenStore, directory string, reader *bufio.Reader, messages *terminaloutput.ToolOutput) error {
	if store == nil {
		return errors.New("saved tokens are not available")
	}
	tokens := store.List(ctx, directory)
	if len(tokens) == 0 {
		return messages.Info("No token is saved.")
	}
	options := []string{}
	for index, token := range tokens {
		options = append(options, fmt.Sprintf("%d. %s (%s)", index+1, token.Host, token.Storage))
	}
	if err := messages.Menu("Select the token to remove", options); err != nil {
		return err
	}
	choice, err := readChoice(reader, messages, len(tokens))
	if err != nil {
		return err
	}
	host := tokens[choice-1].Host
	if err := messages.Info(fmt.Sprintf("Removing the saved token for %s...", host)); err != nil {
		return err
	}
	if err := store.Delete(ctx, directory, host); err != nil {
		return err
	}
	return messages.Success("Removed the saved token for " + host + ". The next sign-in asks for a new one.")
}

func runLocalWizard(ctx context.Context, runner GitRunner, store *TokenStore, status RepositoryStatus, remote GitRemote, reader *bufio.Reader, input io.Reader, messages *terminaloutput.ToolOutput) error {
	if status.CurrentBranch == "" {
		return errors.New("check out a branch before synchronizing with Overleaf")
	}
	if err := messages.Menu("Select the direction", []string{"1. Bring from Overleaf", "2. Send to Overleaf"}); err != nil {
		return err
	}
	choice, err := readChoice(reader, messages, 2)
	if err != nil {
		return err
	}
	direction := LocalBring
	if choice == 2 {
		direction = LocalSend
	}
	if err := messages.Info(fmt.Sprintf("Fetching branches from %s...", remote.Name)); err != nil {
		return err
	}
	branches, environment, err := fetchWithToken(ctx, runner, store, GitRepository{Root: status.Root}, remote, reader, input, messages)
	if err != nil {
		return err
	}
	branch, _ := chooseBranch(branches, "main", "master")
	outgoing, incoming, err := compareLocal(ctx, runner, status.Root, branch.Commit)
	if err != nil {
		return err
	}
	overview := []string{fmt.Sprintf("Folder: %s\nChanged here: %d file(s). Changed on Overleaf: %d file(s).", status.Root, len(outgoing), len(incoming))}
	for _, change := range outgoing {
		overview = append(overview, "here "+change.Status+" "+change.Path)
	}
	for _, change := range incoming {
		overview = append(overview, "overleaf "+change.Status+" "+change.Path)
	}
	if err := messages.Info(strings.Join(overview, "\n")); err != nil {
		return err
	}
	if err := messages.Prompt("Commit message [default: Update from the local folder]"); err != nil {
		return err
	}
	message, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	if message = strings.TrimSpace(message); message == "" {
		message = "Update from the local folder"
	}
	if err := messages.Prompt("Continue? [y/N] (default: n):"); err != nil {
		return err
	}
	confirmation, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	if !isYesConfirmation(confirmation) {
		return messages.Info("Synchronization cancelled; nothing was changed.")
	}
	if err := messages.Info("Synchronizing the local folder..."); err != nil {
		return err
	}
	view := LocalView{OverleafRemote: remote.Name, OverleafBranch: branch.Name, OverleafCommit: branch.Commit}
	commit, err := SyncLocal(ctx, runner, status.Root, view, direction, message, environment)
	if err != nil {
		return err
	}
	return messages.Success(fmt.Sprintf("Synchronized the folder at commit %s.", commit))
}
