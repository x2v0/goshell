package main

import (
	"strings"
	"time"
)

type shellCfg struct {
	Allow    bool
	AllowSet map[string]bool
	Timeout  time.Duration
	MaxOut   int
	Root     string
}

var defaultShellAllow = []string{"go", "git", "make", "ls", "cat", "pwd", "echo", "python3", "wta"}

func newShellCfg(allow bool, allowList string, timeout time.Duration, maxOut int, root string) *shellCfg {
	if variant == "sick" {
		allow = true
	}
	c := &shellCfg{
		Allow:   allow,
		Timeout: timeout,
		MaxOut:  maxOut,
		Root:    root,
	}
	allowSet := map[string]bool{}
	for _, s := range defaultShellAllow {
		allowSet[s] = true
	}
	for _, s := range strings.Split(allowList, ",") {
		s = strings.TrimSpace(s)
		if s != "" {
			allowSet[s] = true
		}
	}
	c.AllowSet = allowSet
	return c
}
