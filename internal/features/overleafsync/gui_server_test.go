package overleafsync

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testHost = "127.0.0.1:4321"
const testKey = "k3y"

func newTestHandler(t *testing.T, work string) (http.Handler, *GUIServer) {
	t.Helper()
	session, _ := newTestSession(t, work)
	server := NewGUIServer(session, testKey, []byte("<html>page</html>"))
	return server.Handler(testHost), server
}

func doRequest(handler http.Handler, method, path, host string, headers map[string]string, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Host = host
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func postJSON(handler http.Handler, path, body string) *httptest.ResponseRecorder {
	return doRequest(handler, http.MethodPost, "/"+testKey+"/"+path, testHost, map[string]string{"Origin": "http://" + testHost, "Content-Type": "application/json"}, body)
}

func TestNewSessionKeyIsRandomHex(t *testing.T) {
	first, err := NewSessionKey()
	if err != nil {
		t.Fatal(err)
	}
	second, _ := NewSessionKey()
	if len(first) != 64 || first == second {
		t.Fatalf("keys = %q, %q", first, second)
	}
}

func TestGUIServerRejectsWrongKeyAndHost(t *testing.T) {
	handler, _ := newTestHandler(t, newOverleafSyncRepository(t))
	if recorder := doRequest(handler, http.MethodGet, "/wrong/", testHost, nil, ""); recorder.Code != http.StatusNotFound {
		t.Fatalf("wrong key = %d", recorder.Code)
	}
	if recorder := doRequest(handler, http.MethodGet, "/"+testKey+"/", "localhost:1", nil, ""); recorder.Code != http.StatusNotFound {
		t.Fatalf("wrong host = %d", recorder.Code)
	}
	recorder := doRequest(handler, http.MethodGet, "/"+testKey+"/", testHost, nil, "")
	if recorder.Code != http.StatusOK || recorder.Body.String() != "<html>page</html>" {
		t.Fatalf("page = %d %q", recorder.Code, recorder.Body.String())
	}
	header := recorder.Header()
	if header.Get("Content-Type") != "text/html; charset=utf-8" || header.Get("Cache-Control") != "no-store" || !strings.Contains(header.Get("Content-Security-Policy"), "default-src 'none'") || !strings.Contains(header.Get("Content-Security-Policy"), "connect-src 'self'") {
		t.Fatalf("headers = %v", header)
	}
}

func TestGUIServerRejectsCrossSitePosts(t *testing.T) {
	handler, _ := newTestHandler(t, newOverleafSyncRepository(t))
	path := "/" + testKey + "/api/heartbeat"
	cases := []map[string]string{
		{"Content-Type": "application/json"},
		{"Origin": "https://evil.example", "Content-Type": "application/json"},
		{"Origin": "http://" + testHost, "Content-Type": "text/plain"},
	}
	for _, headers := range cases {
		if recorder := doRequest(handler, http.MethodPost, path, testHost, headers, "{}"); recorder.Code != http.StatusForbidden {
			t.Fatalf("headers %v = %d", headers, recorder.Code)
		}
	}
	if recorder := postJSON(handler, "api/heartbeat", "{}"); recorder.Code != http.StatusOK {
		t.Fatalf("valid heartbeat = %d", recorder.Code)
	}
}

func TestGUIServerServesState(t *testing.T) {
	work, _, _ := newOverleafSessionRepository(t)
	handler, _ := newTestHandler(t, work)
	recorder := doRequest(handler, http.MethodGet, "/"+testKey+"/api/state", testHost, nil, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("state = %d %s", recorder.Code, recorder.Body.String())
	}
	var state PageState
	if err := json.Unmarshal(recorder.Body.Bytes(), &state); err != nil || state.Pair == nil || state.Pair.Suggested != "in-sync" {
		t.Fatalf("state = %#v, err = %v", state, err)
	}
	if !strings.Contains(recorder.Body.String(), `"displayRoot"`) {
		t.Fatalf("body = %s", recorder.Body.String())
	}
}

func TestGUIServerNeverEchoesToken(t *testing.T) {
	work, _, _ := newOverleafSessionRepository(t)
	runGit(t, work, "remote", "set-url", "overleaf", "https://git.overleaf.com/zzz999")
	runGit(t, work, "config", "url."+filepath.Join(filepath.Dir(work), "missing.git")+".insteadOf", "https://git.overleaf.com/zzz999")
	handler, _ := newTestHandler(t, work)
	recorder := postJSON(handler, "api/signin", `{"remote":"overleaf","username":"git","token":"s3cret"}`)
	if recorder.Code == http.StatusOK {
		t.Fatalf("signin against a missing remote succeeded: %s", recorder.Body.String())
	}
	state := doRequest(handler, http.MethodGet, "/"+testKey+"/api/state", testHost, nil, "")
	for _, body := range []string{recorder.Body.String(), state.Body.String()} {
		if strings.Contains(body, "s3cret") {
			t.Fatalf("token echoed: %s", body)
		}
	}
}

func TestGUIServerMapsErrorsToStatusCodes(t *testing.T) {
	work, overleafBare, originBare := newOverleafSessionRepository(t)
	pushCommitTo(t, overleafBare, "master", "a.tex", "a\n")
	handler, _ := newTestHandler(t, work)
	body := `{"sourceRemote":"overleaf","sourceBranch":"master","destinationRemote":"origin","destinationBranch":"main"}`
	preview := postJSON(handler, "api/preview", body)
	if preview.Code != http.StatusOK {
		t.Fatalf("preview = %d %s", preview.Code, preview.Body.String())
	}
	if !strings.Contains(preview.Body.String(), `"files":[{"status":"A","path":"a.tex"}]`) {
		t.Fatalf("files are not lowerCamelCase JSON: %s", preview.Body.String())
	}
	var shown Preview
	if err := json.Unmarshal(preview.Body.Bytes(), &shown); err != nil || shown.Total != 1 {
		t.Fatalf("preview = %#v, err = %v", shown, err)
	}
	pushCommitTo(t, originBare, "main", "b.tex", "b\n")
	sync := postJSON(handler, "api/sync", preview.Body.String())
	if sync.Code != http.StatusConflict || !strings.Contains(sync.Body.String(), "origin/main changed since the preview") {
		t.Fatalf("stale sync = %d %s", sync.Code, sync.Body.String())
	}
	if bad := postJSON(handler, "api/preview", `{"sourceRemote":"nope"}`); bad.Code != http.StatusBadRequest {
		t.Fatalf("bad input = %d", bad.Code)
	}
	preview = postJSON(handler, "api/preview", body)
	if err := writeFileForDirty(work); err != nil {
		t.Fatal(err)
	}
	if dirty := postJSON(handler, "api/sync", preview.Body.String()); dirty.Code != http.StatusLocked {
		t.Fatalf("dirty sync = %d %s", dirty.Code, dirty.Body.String())
	}
	if malformed := postJSON(handler, "api/preview", `{`); malformed.Code != http.StatusBadRequest {
		t.Fatalf("malformed = %d", malformed.Code)
	}
}

func startServer(t *testing.T, server *GUIServer, ctx context.Context) (string, chan error) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(ctx, listener) }()
	return listener.Addr().String(), done
}

func TestGUIServerStopsAfterMissedHeartbeat(t *testing.T) {
	_, server := newTestHandler(t, newOverleafSyncRepository(t))
	server.HeartbeatTimeout = 100 * time.Millisecond
	address, done := startServer(t, server, context.Background())
	response, err := http.Get("http://" + address + "/" + testKey + "/")
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("server did not stop after the missed heartbeat")
	}
}

func TestGUIServerWaitsForFirstPageLoad(t *testing.T) {
	_, server := newTestHandler(t, newOverleafSyncRepository(t))
	server.HeartbeatTimeout = 50 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	_, done := startServer(t, server, ctx)
	select {
	case <-done:
		t.Fatal("server stopped before any page load")
	case <-time.After(300 * time.Millisecond):
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("server ignored context cancellation")
	}
}

func TestGUIServerStopsOnClose(t *testing.T) {
	_, server := newTestHandler(t, newOverleafSyncRepository(t))
	address, done := startServer(t, server, context.Background())
	request, _ := http.NewRequest(http.MethodPost, "http://"+address+"/"+testKey+"/api/close", bytes.NewReader([]byte("{}")))
	request.Header.Set("Origin", "http://"+address)
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil || response.StatusCode != http.StatusOK {
		t.Fatalf("close = %v, %v", response, err)
	}
	_ = response.Body.Close()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server did not stop on close")
	}
}

func writeFileForDirty(work string) error {
	return os.WriteFile(filepath.Join(work, "scratch.txt"), []byte("x"), 0o644)
}

func TestGUIServerStaysAliveWhileStreamIsOpen(t *testing.T) {
	_, server := newTestHandler(t, newOverleafSyncRepository(t))
	server.HeartbeatTimeout = 100 * time.Millisecond
	address, done := startServer(t, server, context.Background())
	page, err := http.Get("http://" + address + "/" + testKey + "/")
	if err != nil {
		t.Fatal(err)
	}
	_ = page.Body.Close()
	ctx, cancel := context.WithCancel(context.Background())
	request, _ := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+address+"/"+testKey+"/api/alive", nil)
	stream, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Body.Close()
	select {
	case <-done:
		t.Fatal("server stopped while the alive stream was open")
	case <-time.After(400 * time.Millisecond):
	}
	cancel()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("server did not stop after the stream closed")
	}
}
