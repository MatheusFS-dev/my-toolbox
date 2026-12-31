package overleafsync

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	terminaloutput "github.com/MatheusFS-dev/my-toolbox/internal/output"
)

const maxPreviewFiles = 200

// ErrStalePreview reports that a branch moved after the preview was shown.
var ErrStalePreview = errors.New("branch changed since the preview")

type stalePreviewError struct{ remote, branch string }

func (err *stalePreviewError) Error() string {
	return fmt.Sprintf("%s/%s changed since the preview. Refresh to see the new state.", err.remote, err.branch)
}

func (err *stalePreviewError) Is(target error) bool { return target == ErrStalePreview }

// InputError reports a request the user can fix.
type InputError struct{ Message string }

func (err *InputError) Error() string { return err.Message }

// Endpoints names the source and destination of one synchronization.
type Endpoints struct {
	SourceRemote      string `json:"sourceRemote"`
	SourceBranch      string `json:"sourceBranch"`
	DestinationRemote string `json:"destinationRemote"`
	DestinationBranch string `json:"destinationBranch"`
}

// BranchView is one fetched branch for display.
type BranchView struct {
	Name        string    `json:"name"`
	Commit      string    `json:"commit"`
	Default     bool      `json:"default"`
	Subject     string    `json:"subject"`
	Author      string    `json:"author"`
	CommittedAt time.Time `json:"committedAt"`
}

// RemoteView is one remote for display. Kind is "overleaf", "repository", or "other".
type RemoteView struct {
	Name         string       `json:"name"`
	URL          string       `json:"url"`
	Kind         string       `json:"kind"`
	ProjectPage  string       `json:"projectPage"`
	Error        string       `json:"error"`
	AuthRequired bool         `json:"authRequired"`
	Branches     []BranchView `json:"branches"`
}

// PairView compares the repository remote with the Overleaf remote.
// Suggested is "to-overleaf", "from-overleaf", "in-sync", or empty when a side is unavailable.
type PairView struct {
	RepositoryRemote string `json:"repositoryRemote"`
	RepositoryBranch string `json:"repositoryBranch"`
	OverleafRemote   string `json:"overleafRemote"`
	OverleafBranch   string `json:"overleafBranch"`
	ToOverleaf       int    `json:"toOverleaf"`
	FromOverleaf     int    `json:"fromOverleaf"`
	Suggested        string `json:"suggested"`
}

// PageState is everything the page needs to draw itself.
type PageState struct {
	Root              string       `json:"root"`
	DisplayRoot       string       `json:"displayRoot"`
	CurrentBranch     string       `json:"currentBranch"`
	Upstream          string       `json:"upstream"`
	DirtyFiles        []string     `json:"dirtyFiles"`
	Ahead             int          `json:"ahead"`
	Remotes           []RemoteView `json:"remotes"`
	Pair              *PairView    `json:"pair"`
	Setup             bool         `json:"setup"`
	RepositoryMissing bool         `json:"repositoryMissing"`
	Notice            string       `json:"notice"`
	NoRepository      bool         `json:"noRepository"`
	Local             *LocalView   `json:"local"`
	Tokens            []SavedToken `json:"tokens"`
	// ImportLocation is the folder suggested as the place for a new project.
	ImportLocation string `json:"importLocation"`
}

// Preview lists what a synchronization would change.
type Preview struct {
	Endpoints
	SourceCommit      string          `json:"sourceCommit"`
	DestinationCommit string          `json:"destinationCommit"`
	DefaultMessage    string          `json:"defaultMessage"`
	Files             []GitFileChange `json:"files"`
	Total             int             `json:"total"`
}

// SyncRequest confirms a previewed synchronization.
type SyncRequest struct {
	Endpoints
	SourceCommit      string `json:"sourceCommit"`
	DestinationCommit string `json:"destinationCommit"`
	Message           string `json:"message"`
}

// SyncOutcome reports the pushed commit or a no-op.
type SyncOutcome struct {
	Commit    string `json:"commit"`
	NoChanges bool   `json:"noChanges"`
}

// Session serves the graphical workflow for one repository.
type Session struct {
	runner      InputGitRunner
	start       string
	directory   string
	messages    *terminaloutput.ToolOutput
	mutex       sync.Mutex
	credentials map[string]SessionCredential
	tokens      *TokenStore
	syncs       int
	lastCommit  string
}

// NewSession creates a session bound to a directory inside a repository.
//
// Args:
//   - runner: Git process boundary with standard input.
//   - directory: Invocation directory.
//   - messages: Terminal output for stage lines. May be nil.
//
// Returns:
//   - *Session: Session safe for concurrent callers. Calls run one at a time.
func NewSession(runner InputGitRunner, directory string, messages *terminaloutput.ToolOutput) *Session {
	return &Session{runner: runner, start: directory, directory: directory, messages: messages, credentials: map[string]SessionCredential{}, tokens: NewTokenStore(runner)}
}

// Summary reports how many synchronizations succeeded and the last commit.
func (session *Session) Summary() (int, string) {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	return session.syncs, session.lastCommit
}

func (session *Session) info(message string) {
	if session.messages != nil {
		_ = session.messages.Info(message)
	}
}

func (session *Session) environment(remote GitRemote) []string {
	credential, signedIn := session.credentials[remote.Name]
	if !signedIn {
		credential, _ = session.tokens.Lookup(remote.PushURL)
	}
	return CredentialEnvironment(remote.PushURL, credential)
}

// scrub removes every stored token from an error message.
func (session *Session) scrub(err error) error {
	if err == nil {
		return nil
	}
	message := err.Error()
	changed := false
	for _, credential := range session.credentials {
		if credential.Token != "" && strings.Contains(message, credential.Token) {
			message = strings.ReplaceAll(message, credential.Token, "***")
			changed = true
		}
	}
	if !changed {
		return err
	}
	return errors.New(message)
}

// State reads the repository and fetches every remote.
//
// Args:
//   - ctx: Cancellation context.
//
// Returns:
//   - PageState: Remotes, branches, and the Overleaf pairing.
//   - error: Missing worktree or unreadable repository.
func (session *Session) State(ctx context.Context) (PageState, error) {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	return session.state(ctx)
}

func (session *Session) state(ctx context.Context) (PageState, error) {
	if _, err := session.runner.Run(ctx, session.directory, nil, "rev-parse", "--show-toplevel"); err != nil {
		return PageState{NoRepository: true, DisplayRoot: displayPath(session.directory), DirtyFiles: []string{}, Remotes: []RemoteView{}, Tokens: session.tokens.List(ctx, session.directory), ImportLocation: session.directory}, nil
	}
	status, err := InspectRepository(ctx, session.runner, session.directory)
	if err != nil {
		return PageState{}, session.scrub(err)
	}
	state := PageState{
		Root: status.Root, DisplayRoot: displayPath(status.Root), CurrentBranch: status.CurrentBranch,
		Upstream: status.Upstream, DirtyFiles: status.DirtyFiles, Ahead: status.Ahead,
		Remotes: []RemoteView{}, Tokens: session.tokens.List(ctx, status.Root),
		ImportLocation: filepath.Dir(status.Root),
	}
	if state.DirtyFiles == nil {
		state.DirtyFiles = []string{}
	}
	pair := PairRemotes(status.Remotes)
	repository := GitRepository{Root: status.Root}
	branchesByRemote := map[string][]GitBranch{}
	for _, remote := range status.Remotes {
		view := RemoteView{Name: remote.Name, URL: remote.ConfiguredURL, Kind: "other", Branches: []BranchView{}}
		if id, ok := OverleafProjectID(remote.ConfiguredURL); ok {
			view.Kind = "overleaf"
			view.ProjectPage = OverleafProjectPage(id)
		} else if pair.HasRepository && remote.Name == pair.Repository.Name {
			view.Kind = "repository"
		}
		session.info(fmt.Sprintf("Fetching %s...", remote.Name))
		branches, fetchErr := fetchRemoteBranches(ctx, session.runner, repository, remote, session.environment(remote))
		if fetchErr != nil {
			fetchErr = session.scrub(fetchErr)
			view.Error = fetchErr.Error()
			view.AuthRequired = IsAuthenticationFailure(fetchErr.Error())
			if view.AuthRequired {
				view.Error = (&AuthRequiredError{Remote: remote.Name}).Error()
			}
		} else {
			branchesByRemote[remote.Name] = branches
			for _, branch := range branches {
				branchView := BranchView{Name: branch.Name, Commit: branch.Commit, Default: branch.Default}
				if summary, describeErr := DescribeCommit(ctx, session.runner, status.Root, branch.Commit); describeErr == nil {
					branchView.Subject, branchView.Author, branchView.CommittedAt = summary.Subject, summary.Author, summary.CommittedAt
				}
				view.Branches = append(view.Branches, branchView)
			}
		}
		state.Remotes = append(state.Remotes, view)
	}
	state.Setup = !pair.HasOverleaf
	state.RepositoryMissing = pair.HasOverleaf && !pair.HasRepository
	if pair.HasOverleaf && pair.HasRepository {
		view := PairView{RepositoryRemote: pair.Repository.Name, OverleafRemote: pair.Overleaf.Name}
		repositoryBranch, repositoryOK := chooseBranch(branchesByRemote[pair.Repository.Name], status.CurrentBranch)
		overleafBranch, overleafOK := chooseBranch(branchesByRemote[pair.Overleaf.Name], "master", "main")
		view.RepositoryBranch, view.OverleafBranch = repositoryBranch.Name, overleafBranch.Name
		if repositoryOK && overleafOK {
			toFiles, toErr := ListSnapshotChanges(ctx, session.runner, status.Root, overleafBranch.Commit, repositoryBranch.Commit)
			fromFiles, fromErr := ListSnapshotChanges(ctx, session.runner, status.Root, repositoryBranch.Commit, overleafBranch.Commit)
			if toErr != nil || fromErr != nil {
				return PageState{}, session.scrub(errors.Join(toErr, fromErr))
			}
			view.ToOverleaf, view.FromOverleaf = len(toFiles), len(fromFiles)
			view.Suggested = suggestDirection(ctx, session.runner, status.Root, view, repositoryBranch, overleafBranch)
		}
		state.Pair = &view
	}
	if state.RepositoryMissing && status.CurrentBranch != "" {
		if overleafBranch, ok := chooseBranch(branchesByRemote[pair.Overleaf.Name], "main", "master"); ok {
			outgoing, incoming, err := compareLocal(ctx, session.runner, status.Root, overleafBranch.Commit)
			if err != nil {
				// A repository that was not cloned from this project still opens.
				state.Notice = session.scrub(err).Error()
				return state, nil
			}
			state.Local = &LocalView{Branch: status.CurrentBranch, OverleafRemote: pair.Overleaf.Name, OverleafBranch: overleafBranch.Name, OverleafCommit: overleafBranch.Commit, Outgoing: outgoing, Incoming: incoming}
		}
	}
	return state, nil
}

func suggestDirection(ctx context.Context, runner GitRunner, root string, view PairView, repository, overleaf GitBranch) string {
	if view.ToOverleaf == 0 && view.FromOverleaf == 0 {
		return "in-sync"
	}
	repositorySummary, repositoryErr := DescribeCommit(ctx, runner, root, repository.Commit)
	overleafSummary, overleafErr := DescribeCommit(ctx, runner, root, overleaf.Commit)
	if repositoryErr == nil && overleafErr == nil && overleafSummary.CommittedAt.After(repositorySummary.CommittedAt) {
		return "from-overleaf"
	}
	return "to-overleaf"
}

func chooseBranch(branches []GitBranch, preferred ...string) (GitBranch, bool) {
	for _, name := range preferred {
		for _, branch := range branches {
			if name != "" && branch.Name == name {
				return branch, true
			}
		}
	}
	if len(branches) == 0 {
		return GitBranch{}, false
	}
	return branches[0], true
}

func displayPath(path string) string {
	home, err := os.UserHomeDir()
	if err == nil && home != "" && (path == home || strings.HasPrefix(path, home+string(os.PathSeparator))) {
		return "~" + strings.TrimPrefix(path, home)
	}
	return path
}

// Connect adds the Overleaf remote and returns the new state.
//
// Args:
//   - ctx: Cancellation context.
//   - name: Remote name chosen by the user.
//   - link: Pasted Overleaf link.
//
// Returns:
//   - PageState: State after the remote was added, with a notice when the link was converted.
//   - error: *InputError for bad input, or a Git failure.
func (session *Session) Connect(ctx context.Context, name, link string) (PageState, error) {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	status, err := InspectRepository(ctx, session.runner, session.directory)
	if err != nil {
		return PageState{}, session.scrub(err)
	}
	normalized, converted, err := NormalizeOverleafLink(link)
	if err != nil {
		return PageState{}, &InputError{Message: err.Error()}
	}
	if err := ValidateRemoteName(strings.TrimSpace(name), status.Remotes); err != nil {
		return PageState{}, &InputError{Message: err.Error()}
	}
	session.info(fmt.Sprintf("Adding remote %s...", strings.TrimSpace(name)))
	if err := ConnectRemote(ctx, session.runner, status.Root, strings.TrimSpace(name), normalized); err != nil {
		return PageState{}, session.scrub(err)
	}
	state, err := session.state(ctx)
	if err != nil {
		return PageState{}, err
	}
	if converted {
		state.Notice = "That was the project page address, so it was converted to " + normalized + "."
	}
	return state, nil
}

// SignIn verifies a token against one remote and optionally remembers it.
//
// Args:
//   - ctx: Cancellation context.
//   - remote: Remote name.
//   - credential: Username and token. The username defaults to git.
//
// Returns:
//   - PageState: State after the fetch with the token.
//   - error: *InputError, *AuthRequiredError when rejected, or a Git failure.
func (session *Session) SignIn(ctx context.Context, remote string, credential SessionCredential) (PageState, error) {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	if strings.TrimSpace(credential.Token) == "" {
		return PageState{}, &InputError{Message: "Paste the Git authentication token first."}
	}
	if credential.Username == "" {
		credential.Username = "git"
	}
	status, err := InspectRepository(ctx, session.runner, session.directory)
	if err != nil {
		return PageState{}, session.scrub(err)
	}
	target, found := findRemote(status.Remotes, remote)
	if !found {
		return PageState{}, &InputError{Message: fmt.Sprintf("Remote %s does not exist.", remote)}
	}
	previous, hadPrevious := session.credentials[target.Name]
	session.credentials[target.Name] = credential
	session.info(fmt.Sprintf("Fetching %s...", target.Name))
	_, fetchErr := fetchRemoteBranches(ctx, session.runner, GitRepository{Root: status.Root}, target, session.environment(target))
	if fetchErr != nil {
		if hadPrevious {
			session.credentials[target.Name] = previous
		} else {
			delete(session.credentials, target.Name)
		}
		if IsAuthenticationFailure(fetchErr.Error()) {
			return PageState{}, &AuthRequiredError{Remote: target.Name, Rejected: true}
		}
		return PageState{}, session.scrubWith(fetchErr, credential)
	}
	if err := session.tokens.Save(ctx, status.Root, target.PushURL, credential); err != nil {
		return PageState{}, session.scrubWith(err, credential)
	}
	return session.state(ctx)
}

func (session *Session) scrubWith(err error, credential SessionCredential) error {
	if credential.Token != "" {
		err = errors.New(strings.ReplaceAll(err.Error(), credential.Token, "***"))
	}
	return session.scrub(err)
}

func findRemote(remotes []GitRemote, name string) (GitRemote, bool) {
	for _, remote := range remotes {
		if remote.Name == name {
			return remote, true
		}
	}
	return GitRemote{}, false
}

type resolvedEndpoints struct {
	status      RepositoryStatus
	source      GitRemote
	destination GitRemote
	sourceTip   string
	destTip     string
}

// resolve fetches both remotes and reads both branch tips. Names must exist.
func (session *Session) resolve(ctx context.Context, endpoints Endpoints) (resolvedEndpoints, error) {
	status, err := InspectRepository(ctx, session.runner, session.directory)
	if err != nil {
		return resolvedEndpoints{}, session.scrub(err)
	}
	source, sourceFound := findRemote(status.Remotes, endpoints.SourceRemote)
	destination, destinationFound := findRemote(status.Remotes, endpoints.DestinationRemote)
	if !sourceFound || !destinationFound {
		return resolvedEndpoints{}, &InputError{Message: "Choose existing source and destination remotes."}
	}
	if source.Name == destination.Name && endpoints.SourceBranch == endpoints.DestinationBranch {
		return resolvedEndpoints{}, &InputError{Message: "Source and destination must differ."}
	}
	resolved := resolvedEndpoints{status: status, source: source, destination: destination}
	repository := GitRepository{Root: status.Root}
	fetched := map[string]bool{}
	for _, remote := range []GitRemote{source, destination} {
		if fetched[remote.Name] {
			continue
		}
		fetched[remote.Name] = true
		session.info(fmt.Sprintf("Fetching %s...", remote.Name))
		if _, fetchErr := fetchRemoteBranches(ctx, session.runner, repository, remote, session.environment(remote)); fetchErr != nil {
			if IsAuthenticationFailure(fetchErr.Error()) {
				return resolvedEndpoints{}, &AuthRequiredError{Remote: remote.Name}
			}
			return resolvedEndpoints{}, session.scrub(fetchErr)
		}
	}
	resolved.sourceTip, err = branchTip(ctx, session.runner, status.Root, source.Name, endpoints.SourceBranch)
	if err != nil {
		return resolvedEndpoints{}, err
	}
	resolved.destTip, err = branchTip(ctx, session.runner, status.Root, destination.Name, endpoints.DestinationBranch)
	if err != nil {
		return resolvedEndpoints{}, err
	}
	return resolved, nil
}

func branchTip(ctx context.Context, runner GitRunner, root, remote, branch string) (string, error) {
	output, err := runner.Run(ctx, root, nil, "rev-parse", "--verify", "--quiet", "refs/remotes/"+remote+"/"+branch+"^{commit}")
	if err != nil || strings.TrimSpace(output) == "" || branch == "" {
		return "", &InputError{Message: fmt.Sprintf("Branch %s does not exist on %s.", branch, remote)}
	}
	return strings.TrimSpace(output), nil
}

func defaultCommitMessage(endpoints Endpoints) string {
	return fmt.Sprintf("Sync %s/%s to %s/%s", endpoints.SourceRemote, endpoints.SourceBranch, endpoints.DestinationRemote, endpoints.DestinationBranch)
}

// Preview fetches both sides and lists the files a sync would change.
//
// Args:
//   - ctx: Cancellation context.
//   - endpoints: Source and destination remotes and branches.
//
// Returns:
//   - Preview: Tips, default message, and at most 200 changed files with the total.
//   - error: *InputError, *AuthRequiredError, or a Git failure.
func (session *Session) Preview(ctx context.Context, endpoints Endpoints) (Preview, error) {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	resolved, err := session.resolve(ctx, endpoints)
	if err != nil {
		return Preview{}, err
	}
	files, err := ListSnapshotChanges(ctx, session.runner, resolved.status.Root, resolved.destTip, resolved.sourceTip)
	if err != nil {
		return Preview{}, session.scrub(err)
	}
	preview := Preview{Endpoints: endpoints, SourceCommit: resolved.sourceTip, DestinationCommit: resolved.destTip, DefaultMessage: defaultCommitMessage(endpoints), Total: len(files), Files: files}
	if len(preview.Files) > maxPreviewFiles {
		preview.Files = preview.Files[:maxPreviewFiles]
	}
	return preview, nil
}

// Sync pushes one synchronization commit when the preview is still current.
//
// Args:
//   - ctx: Cancellation context.
//   - request: Endpoints, previewed tips, and an optional commit message.
//
// Returns:
//   - SyncOutcome: New commit, or NoChanges when the snapshots are identical.
//   - error: ErrDirtyTree, ErrStalePreview, *InputError, *AuthRequiredError, or a Git failure.
func (session *Session) Sync(ctx context.Context, request SyncRequest) (SyncOutcome, error) {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	status, err := InspectRepository(ctx, session.runner, session.directory)
	if err != nil {
		return SyncOutcome{}, session.scrub(err)
	}
	if len(status.DirtyFiles) > 0 {
		return SyncOutcome{}, ErrDirtyTree
	}
	resolved, err := session.resolve(ctx, request.Endpoints)
	if err != nil {
		return SyncOutcome{}, err
	}
	if resolved.sourceTip != request.SourceCommit {
		return SyncOutcome{}, &stalePreviewError{remote: request.SourceRemote, branch: request.SourceBranch}
	}
	if resolved.destTip != request.DestinationCommit {
		return SyncOutcome{}, &stalePreviewError{remote: request.DestinationRemote, branch: request.DestinationBranch}
	}
	message := strings.TrimSpace(request.Message)
	if message == "" {
		message = defaultCommitMessage(request.Endpoints)
	}
	repository := GitRepository{Root: status.Root, OriginalRef: status.CurrentBranch, OriginalCommit: status.CurrentCommit, Remotes: status.Remotes}
	selection := OverleafSyncSelection{
		SourceRemote: resolved.source, SourceBranch: GitBranch{Name: request.SourceBranch, Commit: resolved.sourceTip},
		DestinationRemote: resolved.destination, DestinationBranch: GitBranch{Name: request.DestinationBranch, Commit: resolved.destTip},
		CommitMessage: message, Environment: session.environment(resolved.destination),
	}
	plan, err := PlanOverleafSync(ctx, session.runner, repository, selection)
	if err != nil {
		return SyncOutcome{}, session.scrub(err)
	}
	session.info(fmt.Sprintf("Synchronizing %s/%s to %s/%s...", request.SourceRemote, request.SourceBranch, request.DestinationRemote, request.DestinationBranch))
	result, err := ExecuteOverleafSync(ctx, session.runner, plan)
	if err != nil {
		if IsAuthenticationFailure(err.Error()) {
			return SyncOutcome{}, &AuthRequiredError{Remote: resolved.destination.Name}
		}
		return SyncOutcome{}, session.scrub(err)
	}
	if result.NoChanges {
		return SyncOutcome{NoChanges: true}, nil
	}
	session.syncs++
	session.lastCommit = result.Commit
	return SyncOutcome{Commit: result.Commit}, nil
}

// Folders lists one folder for the folder browser. It uses the
// invocation directory, which never changes, so it does not wait for a running import.
func (session *Session) Folders(path string) (FolderListing, error) {
	return ListFolders(session.start, path)
}

// Import clones an Overleaf project into a new folder and switches the session to it.
//
// Args:
//   - ctx: Cancellation context.
//   - link: Pasted Overleaf link.
//   - typedPath: Folder for the project.
//   - credential: Token, or empty to use a remembered one.
//
// Returns:
//   - PageState: State of the imported folder.
//   - error: *InputError, *AuthRequiredError, or a Git failure.
func (session *Session) Import(ctx context.Context, link, typedPath string, credential SessionCredential) (PageState, error) {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	normalized, _, err := NormalizeOverleafLink(link)
	if err != nil {
		return PageState{}, &InputError{Message: err.Error()}
	}
	path, err := ResolveImportPath(session.directory, typedPath)
	if err != nil {
		return PageState{}, err
	}
	typed := credential.Token != ""
	if !typed {
		credential, _ = session.tokens.Lookup(normalized)
	}
	if credential.Username == "" {
		credential.Username = "git"
	}
	session.info(fmt.Sprintf("Importing the Overleaf project into %s...", path))
	if err := ImportOverleaf(ctx, session.runner, normalized, path, CredentialEnvironment(normalized, credential)); err != nil {
		if IsAuthenticationFailure(err.Error()) {
			return PageState{}, &InputError{Message: "Overleaf needs a valid Git authentication token. Paste one and import again."}
		}
		return PageState{}, session.scrubWith(err, credential)
	}
	session.directory = path
	notice := "Project imported into " + path + "."
	if typed {
		if err := session.tokens.Save(ctx, path, normalized, credential); err != nil {
			notice += " The token could not be saved: " + session.scrubWith(err, credential).Error()
			session.credentials[overleafRemoteName] = credential
		}
	}
	state, err := session.state(ctx)
	state.Notice = notice
	return state, err
}

// LocalRequest confirms a synchronization of the local folder.
type LocalRequest struct {
	Direction      LocalDirection `json:"direction"`
	OverleafRemote string         `json:"overleafRemote"`
	OverleafBranch string         `json:"overleafBranch"`
	OverleafCommit string         `json:"overleafCommit"`
	Message        string         `json:"message"`
}

// SyncFolder brings Overleaf changes into the folder or sends the folder to Overleaf.
//
// Args:
//   - ctx: Cancellation context.
//   - request: Direction, the previewed Overleaf commit, and a commit message.
//
// Returns:
//   - SyncOutcome: Commit the folder is at.
//   - error: ErrStalePreview, ErrConflict, *InputError, *AuthRequiredError, or a Git failure.
func (session *Session) SyncFolder(ctx context.Context, request LocalRequest) (SyncOutcome, error) {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	if request.Direction != LocalBring && request.Direction != LocalSend {
		return SyncOutcome{}, &InputError{Message: "Choose to bring or to send."}
	}
	status, err := InspectRepository(ctx, session.runner, session.directory)
	if err != nil {
		return SyncOutcome{}, session.scrub(err)
	}
	remote, found := findRemote(status.Remotes, request.OverleafRemote)
	if _, isOverleaf := OverleafProjectID(remote.ConfiguredURL); !found || !isOverleaf || status.CurrentBranch == "" {
		return SyncOutcome{}, &InputError{Message: "Check out a branch of a repository that has an Overleaf remote."}
	}
	session.info(fmt.Sprintf("Fetching %s...", remote.Name))
	if _, err := fetchRemoteBranches(ctx, session.runner, GitRepository{Root: status.Root}, remote, session.environment(remote)); err != nil {
		if IsAuthenticationFailure(err.Error()) {
			return SyncOutcome{}, &AuthRequiredError{Remote: remote.Name}
		}
		return SyncOutcome{}, session.scrub(err)
	}
	tip, err := branchTip(ctx, session.runner, status.Root, remote.Name, request.OverleafBranch)
	if err != nil {
		return SyncOutcome{}, err
	}
	if tip != request.OverleafCommit {
		return SyncOutcome{}, &stalePreviewError{remote: remote.Name, branch: request.OverleafBranch}
	}
	message := strings.TrimSpace(request.Message)
	if message == "" {
		message = "Update from the local folder"
	}
	view := LocalView{OverleafRemote: remote.Name, OverleafBranch: request.OverleafBranch, OverleafCommit: tip}
	session.info("Synchronizing the local folder...")
	commit, err := SyncLocal(ctx, session.runner, status.Root, view, request.Direction, message, session.environment(remote))
	if err != nil {
		if IsAuthenticationFailure(err.Error()) {
			return SyncOutcome{}, &AuthRequiredError{Remote: remote.Name}
		}
		return SyncOutcome{}, session.scrub(err)
	}
	session.syncs++
	session.lastCommit = commit
	return SyncOutcome{Commit: commit}, nil
}

// Forget removes one remembered token, or all of them when host is empty.
func (session *Session) Forget(ctx context.Context, host string) (PageState, error) {
	session.mutex.Lock()
	defer session.mutex.Unlock()
	for _, token := range session.tokens.List(ctx, session.directory) {
		if host != "" && token.Host != host {
			continue
		}
		session.info(fmt.Sprintf("Removing the saved token for %s...", token.Host))
		if err := session.tokens.Delete(ctx, session.directory, token.Host); err != nil {
			return PageState{}, session.scrub(err)
		}
	}
	session.credentials = map[string]SessionCredential{}
	return session.state(ctx)
}
