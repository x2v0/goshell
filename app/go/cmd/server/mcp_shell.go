//go:build rw

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/x2v0/goshell/app/go/pkg/repository/github"
)

func init() {
	initMCPShellFn = initMCPShell
}

// initMCPShell — устанавливает mcpShellToolsFn и mcpShellCallFn (замыкания над shCfg).
func initMCPShell(shCfg *shellCfg) {
	mcpShellToolsFn = func(ghRepos map[string]*github.Repo) []toolSpec {
		if shCfg == nil || !shCfg.Allow {
			return nil
		}
		cmds := make([]string, 0, len(shCfg.AllowSet))
		for k := range shCfg.AllowSet {
			cmds = append(cmds, k)
		}
		sort.Strings(cmds)
		return []toolSpec{{
			Name:        "shell_exec",
			Description: "Run a whitelisted command (cmd, args?, cwd?, timeout?). No shell interpretation. Allowed: " + strings.Join(cmds, ", "),
			Annotations: map[string]any{"destructiveHint": true},
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"cmd"},
				"properties": map[string]any{
					"cmd":     map[string]any{"type": "string"},
					"args":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
					"cwd":     map[string]any{"type": "string", "description": "relative to root"},
					"timeout": map[string]any{"type": "number", "description": "seconds (default 30, max 120)"},
				},
			},
		}}
	}
	mcpShellCallFn = func(ctx context.Context, w http.ResponseWriter, req rpcRequest) bool {
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil || p.Name != "shell_exec" {
			return false
		}
		var a struct {
			Cmd     string   `json:"cmd"`
			Args    []string `json:"args"`
			Cwd     string   `json:"cwd"`
			Timeout float64  `json:"timeout"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Cmd == "" {
			mcpToolError(w, req.ID, fmt.Errorf("cmd is required"))
			return true
		}
		if shCfg == nil {
			mcpToolError(w, req.ID, fmt.Errorf("shell disabled (use -allow-shell)"))
			return true
		}
		var to time.Duration
		if a.Timeout > 0 {
			to = time.Duration(a.Timeout * float64(time.Second))
		}
		res, err := shellExec(ctx, shCfg, a.Cmd, a.Args, a.Cwd, to)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return true
		}
		b, _ := json.Marshal(res)
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
		return true
	}
}
