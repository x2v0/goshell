//go:build !web

package main

import (
	"strings"
	"testing"
)

func TestRootHeadless(t *testing.T) {
	srv := newTestServer(t)
	code, body := doReq(t, "GET", srv.URL+"/", nil, "")
	if code != 200 {
		t.Fatalf("expected 200, got %d", code)
	}
	if !strings.Contains(body, "headless") {
		t.Fatalf("expected 'headless' in body, got: %q", body)
	}
}
