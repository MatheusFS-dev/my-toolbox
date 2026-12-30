package overleafsync

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	storageKeyring = "credential manager"
	storageFile    = "private file"
	storageLegacy  = "plain-text Git store"
)

// SavedToken describes one remembered token. It never carries the token.
type SavedToken struct {
	Host    string `json:"host"`
	Storage string `json:"storage"`
}

type tokenEntry struct {
	Storage  string `json:"storage"`
	Username string `json:"username"`
	Token    string `json:"token,omitempty"`
}

// TokenStore remembers tokens per host. A working secure Git credential
// manager holds the token when there is one; otherwise it goes to a file only
// the current user can read. The index file lists hosts so they can be removed.
type TokenStore struct {
	runner InputGitRunner
	path   string
}

// NewTokenStore creates a store kept in the user configuration directory.
func NewTokenStore(runner InputGitRunner) *TokenStore {
	store := &TokenStore{runner: runner}
	if directory, err := os.UserConfigDir(); err == nil {
		store.path = filepath.Join(directory, "my-toolbox", "overleaf-sync-tokens.json")
	}
	return store
}

func webHost(remoteURL string) (scheme, host string, ok bool) {
	parsed, err := url.Parse(strings.TrimSpace(remoteURL))
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return "", "", false
	}
	return parsed.Scheme, parsed.Host, true
}

func (store *TokenStore) read() (map[string]tokenEntry, error) {
	entries := map[string]tokenEntry{}
	if store.path == "" {
		return entries, errors.New("no user configuration directory is available to remember tokens")
	}
	data, err := os.ReadFile(store.path)
	if errors.Is(err, os.ErrNotExist) {
		return entries, nil
	}
	if err != nil {
		return entries, fmt.Errorf("read saved tokens: %w", err)
	}
	if err := json.Unmarshal(data, &entries); err != nil {
		return map[string]tokenEntry{}, fmt.Errorf("read saved tokens: %w", err)
	}
	return entries, nil
}

func (store *TokenStore) write(entries map[string]tokenEntry) error {
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	directory := filepath.Dir(store.path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return fmt.Errorf("save token: %w", err)
	}
	// CreateTemp makes the file readable by the current user only.
	temporary, err := os.CreateTemp(directory, ".tokens-*")
	if err != nil {
		return fmt.Errorf("save token: %w", err)
	}
	defer os.Remove(temporary.Name())
	_, writeErr := temporary.Write(data)
	if err := errors.Join(writeErr, temporary.Close()); err != nil {
		return fmt.Errorf("save token: %w", err)
	}
	if err := os.Rename(temporary.Name(), store.path); err != nil {
		return fmt.Errorf("save token: %w", err)
	}
	return nil
}

// nonInteractive stops Git and Git Credential Manager from opening prompts.
var nonInteractive = []string{"GIT_TERMINAL_PROMPT=0", "GCM_INTERACTIVE=never", "GIT_ASKPASS=", "SSH_ASKPASS="}

// keyringHolds saves the token in the secure manager and reads it back.
func (store *TokenStore) keyringHolds(ctx context.Context, directory, scheme, host string, credential SessionCredential) bool {
	helper, err := store.runner.Run(ctx, directory, nil, "config", "--get", "credential.helper")
	if err != nil || !secureCredentialHelper(helper) {
		return false
	}
	request := "protocol=" + scheme + "\nhost=" + host + "\nusername=" + credential.Username + "\n"
	if _, err := store.runner.RunInput(ctx, directory, nonInteractive, request+"password="+credential.Token+"\n\n", "credential", "approve"); err != nil {
		return false
	}
	answer, err := store.runner.RunInput(ctx, directory, nonInteractive, request+"\n", "credential", "fill")
	return err == nil && strings.Contains(answer, "password="+credential.Token+"\n")
}

// Save remembers a verified token, replacing any earlier one for the host.
// Remotes without a web address (SSH, local paths) need no token.
func (store *TokenStore) Save(ctx context.Context, directory, remoteURL string, credential SessionCredential) error {
	scheme, host, ok := webHost(remoteURL)
	if !ok || credential.Token == "" {
		return nil
	}
	if credential.Username == "" {
		credential.Username = "git"
	}
	entries, err := store.read()
	if err != nil {
		return err
	}
	if _, saved := entries[host]; saved {
		if err := store.Delete(ctx, directory, host); err != nil {
			return err
		}
		delete(entries, host)
	}
	entry := tokenEntry{Storage: storageFile, Username: credential.Username, Token: credential.Token}
	if store.keyringHolds(ctx, directory, scheme, host, credential) {
		entry = tokenEntry{Storage: storageKeyring, Username: credential.Username}
	}
	entries[host] = entry
	return store.write(entries)
}

// Lookup returns a token kept in the private file. Tokens held by a
// credential manager are supplied by Git itself.
func (store *TokenStore) Lookup(remoteURL string) (SessionCredential, bool) {
	_, host, ok := webHost(remoteURL)
	if !ok {
		return SessionCredential{}, false
	}
	entries, err := store.read()
	if err != nil || entries[host].Token == "" {
		return SessionCredential{}, false
	}
	return SessionCredential{Username: entries[host].Username, Token: entries[host].Token}, true
}

// legacyHelpers lists the per-address plain-text settings earlier versions added.
func (store *TokenStore) legacyHelpers(ctx context.Context, directory string) map[string][]string {
	found := map[string][]string{}
	output, err := store.runner.Run(ctx, directory, nil, "config", "--global", "--get-regexp", `^credential\.http.*\.helper$`)
	if err != nil {
		return found
	}
	for _, line := range nonemptyLines(output) {
		key, value, _ := strings.Cut(line, " ")
		address := strings.TrimSuffix(strings.TrimPrefix(key, "credential."), ".helper")
		if _, host, ok := webHost(address); ok && value == "store" {
			found[host] = append(found[host], address)
		}
	}
	return found
}

// List returns the remembered hosts, sorted.
func (store *TokenStore) List(ctx context.Context, directory string) []SavedToken {
	entries, _ := store.read()
	storage := map[string]string{}
	for host := range store.legacyHelpers(ctx, directory) {
		storage[host] = storageLegacy
	}
	for host, entry := range entries {
		storage[host] = entry.Storage
	}
	tokens := []SavedToken{}
	for host, kind := range storage {
		tokens = append(tokens, SavedToken{Host: host, Storage: kind})
	}
	sort.Slice(tokens, func(left, right int) bool { return tokens[left].Host < tokens[right].Host })
	return tokens
}

// Delete forgets the token of one host everywhere this tool may have put it.
func (store *TokenStore) Delete(ctx context.Context, directory, host string) error {
	entries, err := store.read()
	if err != nil {
		return err
	}
	for _, address := range store.legacyHelpers(ctx, directory)[host] {
		parsed, parseErr := url.Parse(address)
		if parseErr != nil {
			continue
		}
		request := "url=" + parsed.String() + "\n\n"
		if _, err := store.runner.RunInput(ctx, directory, nonInteractive, request, "-c", "credential.useHttpPath=true", "credential", "reject"); err != nil {
			return fmt.Errorf("remove token for %s: %w", host, err)
		}
		if _, err := store.runner.Run(ctx, directory, nil, "config", "--global", "--unset-all", "credential."+address+".helper"); err != nil {
			return fmt.Errorf("remove token setting for %s: %w", host, err)
		}
	}
	entry, saved := entries[host]
	if !saved {
		return nil
	}
	if entry.Storage == storageKeyring {
		request := "protocol=https\nhost=" + host + "\nusername=" + entry.Username + "\n\n"
		if _, err := store.runner.RunInput(ctx, directory, nonInteractive, request, "credential", "reject"); err != nil {
			return fmt.Errorf("remove token for %s: %w", host, err)
		}
	}
	delete(entries, host)
	return store.write(entries)
}
