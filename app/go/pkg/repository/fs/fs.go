package fs

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/x2v0/goshell/app/go/pkg/repository"
)

type FS struct {
	root string
	mu   sync.RWMutex
	last time.Time
}

func NewFS(root string) (*FS, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, err
	}
	return &FS{root: abs, last: time.Now()}, nil
}

func (f *FS) safePath(rel string) (string, error) {
	rel = strings.TrimPrefix(rel, "/")
	if rel == "" {
		return f.root, nil
	}
	clean := filepath.Clean(filepath.Join(f.root, rel))
	if clean != f.root && !strings.HasPrefix(clean, f.root+string(os.PathSeparator)) {
		return "", repository.ErrNotFound
	}
	return clean, nil
}

func (f *FS) Get(ctx context.Context, rel string) ([]byte, error) {
	p, err := f.safePath(rel)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return nil, repository.ErrNotFound
	}
	return b, err
}

func (f *FS) List(ctx context.Context, dir string) ([]repository.Entry, error) {
	p, err := f.safePath(dir)
	if err != nil {
		return nil, err
	}
	ents, err := os.ReadDir(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	prefix := strings.TrimPrefix(dir, "/")
	if prefix != "" {
		prefix += "/"
	}
	out := make([]repository.Entry, 0, len(ents))
	for _, e := range ents {
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, repository.Entry{
			Path:    prefix + e.Name(),
			IsDir:   e.IsDir(),
			Size:    info.Size(),
			ModTime: info.ModTime(),
		})
	}
	return out, nil
}

func (f *FS) Save(ctx context.Context, rel string, data []byte) error {
	p, err := f.safePath(rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(p, data, 0o644); err != nil {
		return err
	}
	f.mu.Lock()
	f.last = time.Now()
	f.mu.Unlock()
	return nil
}

func (f *FS) Refresh() repository.RefreshResult {
	return repository.RefreshResult{Success: true}
}

func (f *FS) LastModified() time.Time {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.last
}

func (f *FS) Close() error { return nil }

var _ repository.Repository = (*FS)(nil)
