package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestRefreshNoDeadlock — регрессия BUG-020: дубль treeMu.Lock в Refresh().
// Если deadlock — горутина не завершится, тест упадёт по таймауту.
func TestRefreshNoDeadlock(t *testing.T) {
	r := &Repo{}
	done := make(chan struct{})
	go func() {
		r.Refresh()
		close(done)
	}()
	select {
	case <-done:
		// ok
	case <-time.After(2 * time.Second):
		t.Fatal("Refresh() deadlock: не завершился за 2s")
	}
}

// TestRefreshClearsCache — Refresh() обнуляет treeCache/treeExp.
func TestRefreshClearsCache(t *testing.T) {
	r := &Repo{
		treeCache: &treeResp{},
		treeExp:   time.Now().Add(time.Hour),
	}
	r.Refresh()
	if r.treeCache != nil {
		t.Error("treeCache не очищен")
	}
	if !r.treeExp.IsZero() {
		t.Error("treeExp не очищен")
	}
}

// TestGetETag304 — GH-26: Get с истёкшим кэшем шлёт If-None-Match, 304 -> данные из кэша.
func TestGetETag304(t *testing.T) {
	const etag = "\"v1\""
	var hits200, hits304 int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/contents/x") {
			if r.Header.Get("If-None-Match") == etag {
				hits304++
				w.WriteHeader(304)
				return
			}
			hits200++
			w.Header().Set("ETag", etag)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"content":"aGVsbG8=","encoding":"base64","sha":"s1"}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	r := &Repo{
		owner: "o", repo: "r", branch: "main",
		base: srv.URL, client: srv.Client(),
	}
	ctx := context.Background()

	// 1-й Get: 200, кэш с etag
	d1, err := r.Get(ctx, "x")
	if err != nil {
		t.Fatalf("Get #1: %v", err)
	}
	if string(d1) != "hello" {
		t.Fatalf("Get #1 data: %q", d1)
	}
	if hits200 != 1 {
		t.Fatalf("hits200: %d, want 1", hits200)
	}
	if r.contentCache["x"].etag != etag {
		t.Fatalf("etag в кэше: %q", r.contentCache["x"].etag)
	}

	// Состарить кэш
	r.contentCache["x"] = contentEntry{
		etag: r.contentCache["x"].etag,
		data: r.contentCache["x"].data,
		exp:  time.Now().Add(-time.Second),
	}

	// 2-й Get: If-None-Match -> 304 -> из кэша
	d2, err := r.Get(ctx, "x")
	if err != nil {
		t.Fatalf("Get #2: %v", err)
	}
	if string(d2) != "hello" {
		t.Fatalf("Get #2 data: %q", d2)
	}
	if hits200 != 1 {
		t.Fatalf("hits200 после #2: %d, want 1 (304 не должен быть 200)", hits200)
	}
	if hits304 != 1 {
		t.Fatalf("hits304: %d, want 1", hits304)
	}
}
