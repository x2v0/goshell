package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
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

type shellResult struct {
	Stdout    string `json:"stdout"`
	Stderr    string `json:"stderr"`
	ExitCode  int    `json:"exit_code"`
	Truncated bool   `json:"truncated,omitempty"`
	TimedOut  bool   `json:"timed_out,omitempty"`
}

var defaultShellAllow = []string{"go", "git", "make", "ls", "cat", "pwd", "echo", "python3", "wta"}

func newShellCfg(allow bool, allowList string, timeout time.Duration, maxOut int, root string) *shellCfg {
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

func shellDenied(cmd string, args []string) error {
	switch cmd {
	case "rm", "rmdir", "shutdown", "reboot", "kill", "killall", "pkill", "dd", "mkfs", "chmod", "chown", "chroot", "mount", "umount":
		return fmt.Errorf("command denied: %s", cmd)
	case "git":
		for _, a := range args {
			switch a {
			case "--force", "-f":
				return fmt.Errorf("git flag denied: %s", a)
			case "--mirror":
				return fmt.Errorf("git flag denied: %s", a)
			}
		}
		if len(args) > 0 && args[0] == "push" {
			for _, a := range args {
				if a == "--delete" || a == "-d" {
					return fmt.Errorf("git push --delete denied")
				}
			}
		}
	}
	return nil
}

func shellExec(ctx context.Context, cfg *shellCfg, cmd string, args []string, cwd string, timeout time.Duration) (*shellResult, error) {
	if !cfg.Allow {
		return nil, errors.New("shell disabled (use -allow-shell)")
	}
	if cmd == "" {
		return nil, errors.New("cmd is required")
	}
	if strings.ContainsAny(cmd, "/ ") {
		return nil, fmt.Errorf("invalid cmd: %q", cmd)
	}
	if err := shellDenied(cmd, args); err != nil {
		return nil, err
	}
	if !cfg.AllowSet[cmd] {
		return nil, fmt.Errorf("command not allowed: %s (use -shell-allow)", cmd)
	}
	workDir := cfg.Root
	if cwd != "" {
		clean := filepath.Clean(filepath.Join(cfg.Root, cwd))
		rel, err := filepath.Rel(cfg.Root, clean)
		if err != nil || strings.HasPrefix(rel, "..") {
			return nil, fmt.Errorf("cwd outside root: %q", cwd)
		}
		workDir = clean
	}
	if timeout <= 0 {
		timeout = cfg.Timeout
	}
	if timeout > 120*time.Second {
		timeout = 120 * time.Second
	}
	tctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	c := exec.CommandContext(tctx, cmd, args...)
	c.Dir = workDir
	var outBuf, errBuf bytes.Buffer
	c.Stdout = &outBuf
	c.Stderr = &errBuf
	err := c.Run()
	res := &shellResult{}
	if tctx.Err() == context.DeadlineExceeded {
		res.TimedOut = true
	}
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			res.ExitCode = ee.ExitCode()
		} else if !res.TimedOut {
			return nil, err
		}
	}
	res.Stdout = truncate(outBuf.String(), cfg.MaxOut, &res.Truncated)
	res.Stderr = truncate(errBuf.String(), cfg.MaxOut, &res.Truncated)
	return res, nil
}

func truncate(s string, max int, truncated *bool) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	*truncated = true
	return s[:max] + "\n... (truncated)"
}
