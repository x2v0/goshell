//go:build rw

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/x2v0/goshell/pkg/mcp"
)

func init() {
	registerShellFn = registerShell
}

// registerShell — shell_exec tool (whitelist/deny/cwd/timeout).
// Вызывается из main.go (hook registerShellFn — nil в ro).
func registerShell(m *mcp.MCP, shCfg *shellCfg) {
	if shCfg == nil || !shCfg.Allow {
		return
	}
	cmds := make([]string, 0, len(shCfg.AllowSet))
	for k := range shCfg.AllowSet {
		cmds = append(cmds, k)
	}
	sort.Strings(cmds)
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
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
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Cmd     string   `json:"cmd"`
				Args    []string `json:"args"`
				Cwd     string   `json:"cwd"`
				Timeout float64  `json:"timeout"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Cmd == "" {
				return toolErr(fmt.Errorf("cmd is required")), nil
			}
			var to time.Duration
			if a.Timeout > 0 {
				to = time.Duration(a.Timeout * float64(time.Second))
			}
			res, err := shellExec(ctx, shCfg, a.Cmd, a.Args, a.Cwd, to)
			if err != nil {
				return toolErr(err), nil
			}
			b, _ := json.Marshal(res)
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})
}
