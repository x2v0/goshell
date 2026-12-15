//go:build !rw
package main

import (
	"context"

	"strings"

	"github.com/x2v0/goshell/app/go/pkg/repository"
	"github.com/x2v0/goshell/app/go/pkg/repository/github"
	"github.com/x2v0/goshell/app/go/pkg/repository/fs"
)

type readOnlyRepo struct{ repository.Repository }

func (r readOnlyRepo) Save(ctx context.Context, rel string, data []byte) error {
	return repository.ErrReadOnly
}

func setupStorage(root, storageURL string) (repository.Repository, error) {
	if strings.HasPrefix(storageURL, "github://") {
		gh, err := github.New(storageURL)
		if err != nil {
			return nil, err
		}
		return readOnlyRepo{gh}, nil
	}
	inner, err := fs.NewFS(root)
	if err != nil {
		return nil, err
	}
	return readOnlyRepo{inner}, nil
}
