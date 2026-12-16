package main

import (
	"path/filepath"
	"sort"
	"time"

	"github.com/x2v0/goshell/app/go/pkg/repository/github"
)

type ShellOpts struct {
	Allow    bool     `json:"allow"`
	AllowSet []string `json:"allowSet,omitempty"`
	Timeout  string   `json:"timeout,omitempty"`
	MaxOut   int      `json:"maxOutput,omitempty"`
}

type Options struct {
	Root      string    `json:"root"`
	Mode      string    `json:"mode"`
	Variant   string    `json:"variant"`
	Version   string    `json:"version"`
	Endpoints []string  `json:"endpoints"`
	GitHub    []string  `json:"github,omitempty"`
	Shell     *ShellOpts `json:"shell,omitempty"`
	Storage   string    `json:"storage,omitempty"`
}

func buildOptions(root, storageURL string, ghRepos map[string]*github.Repo, shCfg *shellCfg) Options {
	opts := Options{
		Root:      filepath.Base(root),
		Mode:      mode,
		Variant:   variant,
		Version:   version,
		Endpoints: []string{"/api/logs", "/api/files", "/api/options", "/api/events", "/api/ws", "/mcp"},
		Storage:   storageScheme(storageURL),
	}
	if len(ghRepos) > 0 {
		repos := make([]string, 0, len(ghRepos))
		for k := range ghRepos {
			repos = append(repos, k)
		}
		sort.Strings(repos)
		opts.GitHub = repos
	}
	if mode == "rw" && shCfg != nil && shCfg.Allow {
		cmds := make([]string, 0, len(shCfg.AllowSet))
		for k := range shCfg.AllowSet {
			cmds = append(cmds, k)
		}
		sort.Strings(cmds)
		opts.Shell = &ShellOpts{
			Allow:    true,
			AllowSet: cmds,
			Timeout:  shCfg.Timeout.String(),
			MaxOut:   shCfg.MaxOut,
		}
	}
	return opts
}

func storageScheme(u string) string {
	if u == "" {
		return ""
	}
	for i := 0; i < len(u); i++ {
		if u[i] == ':' {
			return u[:i]
		}
	}
	return u
}

// ensure time import (Timeout.String)
var _ = time.Second
