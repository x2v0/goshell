//go:build web

package main

import (
	"strings"
	"testing"
)

func TestRootTokenInjected(t *testing.T) {
	srv := newTestServer(t)
	code, body := doReq(t, "GET", srv.URL+"/", nil, "")
	if code != 200 {
		t.Fatalf("expected 200, got %d", code)
	}
	want := "window.API_TOKEN = '" + testToken + "'"
	if !strings.Contains(body, want) {
		t.Fatalf("token not injected; want %q in body (got %d bytes)", want, len(body))
	}
}

func TestAppJsServed(t *testing.T) {
	srv := newTestServer(t)
	code, body := doReq(t, "GET", srv.URL+"/ui/app.js", nil, "")
	if code != 200 {
		t.Fatalf("expected 200, got %d", code)
	}
	if !strings.Contains(body, "API_TOKEN") {
		t.Fatalf("app.js missing API_TOKEN reference (got %d bytes)", len(body))
	}
}

func TestStyleCssServed(t *testing.T) {
	srv := newTestServer(t)
	code, body := doReq(t, "GET", srv.URL+"/ui/style.css", nil, "")
	if code != 200 {
		t.Fatalf("expected 200, got %d", code)
	}
	if len(body) == 0 {
		t.Fatalf("style.css empty")
	}
}
