//go:build !rw
package main

import (
	"github.com/x2v0/goshell/app/go/pkg/repository"
	"github.com/x2v0/goshell/app/go/pkg/repository/fs"
)

func setupStorage(root, storageURL string) (repository.Repository, error) {
	return fs.NewFS(root)
}
