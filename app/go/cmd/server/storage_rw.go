//go:build rw
package main

import (
	"context"

	"strings"

	"github.com/x2v0/goshell/app/go/pkg/repository"
	"github.com/x2v0/goshell/app/go/pkg/repository/github"
	"github.com/x2v0/goshell/app/go/pkg/repository/fs"
	"github.com/x2v0/goshell/app/go/pkg/repository/safblob"
)

func setupStorage(root, storageURL string) (repository.Repository, error) {
	if strings.HasPrefix(storageURL, "github://") {
		return github.New(storageURL)
	}
	if storageURL != "" {
		return safblob.New(context.Background(), storageURL)
	}
	return fs.NewFS(root)
}
