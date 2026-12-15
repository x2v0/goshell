package github

import (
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
