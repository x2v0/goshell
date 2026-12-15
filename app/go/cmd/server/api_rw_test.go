//go:build rw

package main

import (
	"strings"
	"testing"
)

func TestFilesPostRW(t *testing.T) {
	srv := newTestServer(t)
	code, body := doReq(t, "POST", srv.URL+"/api/files", map[string]string{
		"Authorization": "Bearer " + testToken,
	}, `{"path":"x.md","content":"hi","requestId":"rw-1"}`)
	if code != 200 {
		t.Fatalf("expected 200, got %d: %s", code, body)
	}
	code, body = doReq(t, "GET", srv.URL+"/api/files", map[string]string{
		"Authorization": "Bearer " + testToken,
	}, "")
	if code != 200 {
		t.Fatalf("GET after POST: expected 200, got %d", code)
	}
	if !strings.Contains(body, `"x.md"`) {
		t.Fatalf("x.md not in listing after POST: %s", body)
	}
}
