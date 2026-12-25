//go:build rw && web && sick

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/x2v0/goshell/app/go/pkg/mesh"
	"github.com/x2v0/goshell/app/go/pkg/repository/github"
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
	initMCPMeshFn = initMCPMesh
}

// initMCPMesh — устанавливает mcpMeshToolsFn и mcpMeshCallFn (замыкания над mesh).
func initMCPMesh() {
	mcpMeshToolsFn = func(ghRepos map[string]*github.Repo) []toolSpec {
		return []toolSpec{
			{
				Name:        "mesh_status",
				Description: "Yggdrasil mesh status: address, connected, LAN, direct.",
				InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
			},
			{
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
			{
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
		}
	}
	mcpMeshCallFn = func(ctx context.Context, w http.ResponseWriter, req rpcRequest) bool {
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return false
		}
		if p.Name != "mesh_status" && p.Name != "mesh_lan" && p.Name != "mesh_direct" {
			return false
		}
		n := mesh.Get()
		if n == nil {
			mcpToolError(w, req.ID, fmt.Errorf("mesh not started"))
			return true
		}
		switch p.Name {
		case "mesh_status":
			b, _ := json.Marshal(n.Status())
			mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
			return true
		case "mesh_lan":
			var a struct {
				Enabled  bool   `json:"enabled"`
				Password string `json:"password"`
			}
			if err := json.Unmarshal(p.Arguments, &a); err != nil {
				mcpToolError(w, req.ID, fmt.Errorf("bad arguments: %v", err))
				return true
			}
			if err := mesh.SetLAN(a.Enabled, a.Password); err != nil {
				mcpToolError(w, req.ID, err)
				return true
			}
			b, _ := json.Marshal(map[string]any{"ok": true, "lan": a.Enabled})
			mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
			return true
		case "mesh_direct":
			var a struct {
				Action string `json:"action"`
				Peer   string `json:"peer"`
			}
			if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Action == "" {
				mcpToolError(w, req.ID, fmt.Errorf("action is required"))
				return true
			}
			switch a.Action {
			case "enable":
				mesh.SetDirect(true)
			case "disable":
				mesh.SetDirect(false)
			case "allow":
				if a.Peer == "" {
					mcpToolError(w, req.ID, fmt.Errorf("peer is required for allow"))
					return true
				}
				mesh.AllowDirect(a.Peer)
			case "start":
				if a.Peer == "" {
					mcpToolError(w, req.ID, fmt.Errorf("peer is required for start"))
					return true
				}
				mesh.StartDirect(a.Peer)
			default:
				mcpToolError(w, req.ID, fmt.Errorf("unknown action: %s", a.Action))
				return true
			}
			b, _ := json.Marshal(map[string]any{"ok": true, "action": a.Action})
			mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
			return true
		}
		return false
	}
}
