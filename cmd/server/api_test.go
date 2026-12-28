package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/x2v0/goshell/pkg/events"
)

const testToken = "test-token-xyz"

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	dir := t.TempDir()
	repo, err := setupStorage(dir, "")
	if err != nil {
		t.Fatalf("setupStorage: %v", err)
	}
	mux := setupMux(repo, dir, testToken, events.NewBus(100), nil, Options{}, nil, false, "", nil)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func doReq(t *testing.T, method, url string, headers map[string]string, body string) (int, string) {
	t.Helper()
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, url, r)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestAuthUnauthorized(t *testing.T) {
	srv := newTestServer(t)
	code, _ := doReq(t, "GET", srv.URL+"/api/options", nil, "")
	if code != 401 {
		t.Fatalf("expected 401, got %d", code)
	}
}

func TestAuthBearer(t *testing.T) {
	srv := newTestServer(t)
	code, _ := doReq(t, "GET", srv.URL+"/api/options", map[string]string{
		"Authorization": "Bearer " + testToken,
	}, "")
	if code != 200 {
		t.Fatalf("expected 200, got %d", code)
	}
}

func TestAuthQueryRejected(t *testing.T) {
	srv := newTestServer(t)
	code, _ := doReq(t, "GET", srv.URL+"/api/options?token="+testToken, nil, "")
	if code != 401 {
		t.Fatalf("expected 401 (API-02: query credentials disallowed), got %d", code)
	}
}

func TestFilesGet(t *testing.T) {
	srv := newTestServer(t)
	code, body := doReq(t, "GET", srv.URL+"/api/files", map[string]string{
		"Authorization": "Bearer " + testToken,
	}, "")
	if code != 200 {
		t.Fatalf("expected 200, got %d", code)
	}
	var arr []interface{}
	if err := json.Unmarshal([]byte(body), &arr); err != nil {
		t.Fatalf("expected JSON array, got %q: %v", body, err)
	}
}
