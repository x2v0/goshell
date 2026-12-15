package repository

import (
	"context"
	"errors"
	"time"
)

type Entry struct {
	Path    string    `json:"Path"`
	IsDir   bool      `json:"IsDir"`
	Size    int64     `json:"Size"`
	ModTime time.Time `json:"ModTime"`
}

type RefreshResult struct {
	Files   int
	Dirs    int
	Error   string
	Success bool
}

var (
	ErrNotFound = errors.New("repository: not found")
	ErrReadOnly = errors.New("repository: read-only")
	ErrIncomplete = errors.New("repository: incomplete")
	ErrUnknownResult = errors.New("repository: unknown result")
)

type Repository interface {
	Get(ctx context.Context, path string) ([]byte, error)
	List(ctx context.Context, dir string) ([]Entry, error)
	Save(ctx context.Context, path string, data []byte) error
	Refresh() RefreshResult
	LastModified() time.Time
	Close() error
}
