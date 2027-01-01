package overleafsync

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	defaultHeartbeatTimeout = 20 * time.Second
	maxRequestBody          = 64 << 10
	contentSecurityPolicy   = "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; img-src data:; base-uri 'none'; form-action 'none'"
)

// NewSessionKey returns 32 random bytes, hex encoded, for the page address.
func NewSessionKey() (string, error) {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return hex.EncodeToString(buffer), nil
}

// GUIServer serves the embedded page and its JSON API for one session.
type GUIServer struct {
	// HeartbeatTimeout is how long the server waits after the last sign of
	// life from a loaded page before it stops. The default is 20 seconds.
	HeartbeatTimeout time.Duration

	session *Session
	key     string
	page    []byte

	mutex    sync.Mutex
	loaded   bool
	lastBeat time.Time
	stopOnce sync.Once
	stop     chan struct{}
}

// NewGUIServer creates a server for one session key and page.
//
// Args:
//   - session: Git session behind the API.
//   - key: Random path segment that guards every route.
//   - page: HTML served at the root.
//
// Returns:
//   - *GUIServer: Server with the default heartbeat timeout.
func NewGUIServer(session *Session, key string, page []byte) *GUIServer {
	return &GUIServer{HeartbeatTimeout: defaultHeartbeatTimeout, session: session, key: key, page: page, stop: make(chan struct{})}
}

func (server *GUIServer) touch() {
	server.mutex.Lock()
	server.loaded = true
	server.lastBeat = time.Now()
	server.mutex.Unlock()
}

func (server *GUIServer) requestStop() { server.stopOnce.Do(func() { close(server.stop) }) }

// Handler returns the HTTP handler for one listen address.
//
// Args:
//   - host: Exact Host header value expected, 127.0.0.1:<port>.
//
// Returns:
//   - http.Handler: Handler that answers 404 for any other host or key.
func (server *GUIServer) Handler(host string) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		header := writer.Header()
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("Referrer-Policy", "no-referrer")
		header.Set("Cache-Control", "no-store")
		if request.Host != host {
			http.NotFound(writer, request)
			return
		}
		trimmed := strings.TrimPrefix(request.URL.Path, "/")
		segment, rest, _ := strings.Cut(trimmed, "/")
		if subtle.ConstantTimeCompare([]byte(segment), []byte(server.key)) != 1 {
			http.NotFound(writer, request)
			return
		}
		route := request.Method + " " + rest
		if request.Method == http.MethodPost {
			if request.Header.Get("Origin") != "http://"+host || !strings.HasPrefix(request.Header.Get("Content-Type"), "application/json") {
				writeJSON(writer, http.StatusForbidden, map[string]string{"error": "Request refused."})
				return
			}
			request.Body = http.MaxBytesReader(writer, request.Body, maxRequestBody)
		}
		switch route {
		case "GET ":
			server.touch()
			header.Set("Content-Type", "text/html; charset=utf-8")
			header.Set("Content-Security-Policy", contentSecurityPolicy)
			_, _ = writer.Write(server.page)
		case "GET api/state":
			state, err := server.session.State(request.Context())
			respond(writer, state, err, "")
		case "GET api/alive":
			server.holdOpen(writer, request)
		case "POST api/connect":
			var body struct{ Name, Link string }
			if !decode(writer, request, &body) {
				return
			}
			state, err := server.session.Connect(request.Context(), body.Name, body.Link)
			respond(writer, state, err, "")
		case "POST api/signin":
			var body struct{ Remote, Username, Token string }
			if !decode(writer, request, &body) {
				return
			}
			state, err := server.session.SignIn(request.Context(), body.Remote, SessionCredential{Username: body.Username, Token: body.Token})
			respond(writer, state, err, body.Token)
		case "POST api/preview":
			var body Endpoints
			if !decode(writer, request, &body) {
				return
			}
			preview, err := server.session.Preview(request.Context(), body)
			respond(writer, preview, err, "")
		case "POST api/sync":
			var body SyncRequest
			if !decode(writer, request, &body) {
				return
			}
			outcome, err := server.session.Sync(request.Context(), body)
			respond(writer, outcome, err, "")
		case "POST api/import":
			var body struct{ Link, Path, Token string }
			if !decode(writer, request, &body) {
				return
			}
			state, err := server.session.Import(request.Context(), body.Link, body.Path, SessionCredential{Token: body.Token})
			respond(writer, state, err, body.Token)
		case "POST api/folders":
			var body struct{ Path string }
			if !decode(writer, request, &body) {
				return
			}
			listing, err := server.session.Folders(body.Path)
			respond(writer, listing, err, "")
		case "POST api/local":
			var body LocalRequest
			if !decode(writer, request, &body) {
				return
			}
			outcome, err := server.session.SyncFolder(request.Context(), body)
			respond(writer, outcome, err, "")
		case "POST api/forget":
			var body struct{ Host string }
			if !decode(writer, request, &body) {
				return
			}
			state, err := server.session.Forget(request.Context(), body.Host)
			respond(writer, state, err, "")
		case "POST api/heartbeat":
			server.touch()
			writeJSON(writer, http.StatusOK, map[string]bool{"ok": true})
		case "POST api/close":
			writeJSON(writer, http.StatusOK, map[string]bool{"ok": true})
			server.requestStop()
		default:
			http.NotFound(writer, request)
		}
	})
}

// holdOpen keeps one response open so a hidden browser tab, whose timers are
// throttled, still counts as alive for as long as the connection lasts.
func (server *GUIServer) holdOpen(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	writer.WriteHeader(http.StatusOK)
	flusher, canFlush := writer.(http.Flusher)
	interval := server.HeartbeatTimeout / 4
	if interval < 5*time.Millisecond {
		interval = 5 * time.Millisecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		server.touch()
		if _, err := writer.Write([]byte("\n")); err != nil {
			return
		}
		if canFlush {
			flusher.Flush()
		}
		select {
		case <-request.Context().Done():
			return
		case <-server.stop:
			return
		case <-ticker.C:
		}
	}
}

func decode(writer http.ResponseWriter, request *http.Request, target any) bool {
	if err := json.NewDecoder(request.Body).Decode(target); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "The request could not be read."})
		return false
	}
	return true
}

func respond(writer http.ResponseWriter, value any, err error, secret string) {
	if err == nil {
		writeJSON(writer, http.StatusOK, value)
		return
	}
	message := err.Error()
	if secret != "" {
		message = strings.ReplaceAll(message, secret, "***")
	}
	body := map[string]string{"error": message}
	status := http.StatusInternalServerError
	var auth *AuthRequiredError
	var input *InputError
	switch {
	case errors.As(err, &auth):
		status = http.StatusUnauthorized
		body["authRemote"] = auth.Remote
	case errors.Is(err, ErrStalePreview), errors.Is(err, ErrConflict):
		status = http.StatusConflict
	case errors.Is(err, ErrDirtyTree):
		status = http.StatusLocked
	case errors.As(err, &input):
		status = http.StatusBadRequest
	}
	writeJSON(writer, status, body)
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

// Serve runs the server until close, a missed heartbeat after the first page
// load, or cancellation of ctx.
//
// Args:
//   - ctx: Cancellation context.
//   - listener: Listener bound to 127.0.0.1.
//
// Returns:
//   - error: Listener failure. A normal stop returns nil.
func (server *GUIServer) Serve(ctx context.Context, listener net.Listener) error {
	httpServer := &http.Server{Handler: server.Handler(listener.Addr().String()), ReadHeaderTimeout: 10 * time.Second}
	failed := make(chan error, 1)
	go func() {
		if err := httpServer.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			failed <- err
		}
	}()
	interval := server.HeartbeatTimeout / 4
	if interval < 5*time.Millisecond {
		interval = 5 * time.Millisecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	var result error
wait:
	for {
		select {
		case <-ctx.Done():
			break wait
		case <-server.stop:
			break wait
		case result = <-failed:
			break wait
		case <-ticker.C:
			server.mutex.Lock()
			expired := server.loaded && time.Since(server.lastBeat) > server.HeartbeatTimeout
			server.mutex.Unlock()
			if expired {
				break wait
			}
		}
	}
	server.requestStop()
	shutdown, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdown); err != nil {
		_ = httpServer.Close()
	}
	return result
}
