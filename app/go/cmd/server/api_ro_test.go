//go:build !rw

package main

import "testing"

func TestFilesPostRO(t *testing.T) {
	srv := newTestServer(t)
	code, body := doReq(t, "POST", srv.URL+"/api/files", map[string]string{
		"Authorization": "Bearer " + testToken,
	}, `{"path":"x.md","content":"hi","requestId":"ro-1"}`)
	if code != 405 {
		t.Fatalf("expected 405 (read-only), got %d: %s", code, body)
	}
}
