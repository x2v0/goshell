//go:build rw && web && sick

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/x2v0/goshell/pkg/mcp"
	"github.com/x2v0/goshell/pkg/mesh"
)

// initMesh — запускает Yggdrasil-нод в sick-сборке (compile-time).
// Вызывается из main.go после newShellCfg.
func initMesh() {
	n, err := mesh.Init()
	if err != nil {
		log.Printf("[mesh] init: %v", err)
		return
	}
	log.Printf("[mesh] started, address=%s", n.Status()["address"])
}

func init() {
	initMeshFn = initMesh
	registerMeshFn = registerMesh
}

// registerMesh — mesh_status, mesh_lan, mesh_direct (Yggdrasil).
func registerMesh(m *mcp.MCP) {
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "mesh_status",
			Description: "Yggdrasil mesh status: address, connected, LAN, direct.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			n := mesh.Get()
			if n == nil {
				return toolErr(fmt.Errorf("mesh not started")), nil
			}
			b, _ := json.Marshal(n.Status())
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "mesh_lan",
			Description: "Yggdrasil LAN discovery: enable/disable, optional password.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"enabled"},
				"properties": map[string]any{
					"enabled":  map[string]any{"type": "boolean"},
					"password": map[string]any{"type": "string", "description": "optional LAN password"},
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Enabled  bool   `json:"enabled"`
				Password string `json:"password"`
			}
			if err := json.Unmarshal(args, &a); err != nil {
				return toolErr(fmt.Errorf("bad arguments: %v", err)), nil
			}
			if err := mesh.SetLAN(a.Enabled, a.Password); err != nil {
				return toolErr(err), nil
			}
			b, _ := json.Marshal(map[string]any{"ok": true, "lan": a.Enabled})
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "mesh_direct",
			Description: "Yggdrasil direct links: enable/disable, allow/start with peer.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"action"},
				"properties": map[string]any{
					"action": map[string]any{"type": "string", "description": "enable | disable | allow | start"},
					"peer":   map[string]any{"type": "string", "description": "peer IPv6 (for allow/start)"},
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Action string `json:"action"`
				Peer   string `json:"peer"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Action == "" {
				return toolErr(fmt.Errorf("action is required")), nil
			}
			switch a.Action {
			case "enable":
				mesh.SetDirect(true)
			case "disable":
				mesh.SetDirect(false)
			case "allow":
				if a.Peer == "" {
					return toolErr(fmt.Errorf("peer is required for allow")), nil
				}
				mesh.AllowDirect(a.Peer)
			case "start":
				if a.Peer == "" {
					return toolErr(fmt.Errorf("peer is required for start")), nil
				}
				mesh.StartDirect(a.Peer)
			default:
				return toolErr(fmt.Errorf("unknown action: %s", a.Action)), nil
			}
			b, _ := json.Marshal(map[string]any{"ok": true, "action": a.Action})
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})
}
