package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/x2v0/goshell/pkg/events"
	"github.com/x2v0/goshell/pkg/mcp"
	"github.com/x2v0/goshell/pkg/repository"
)

// toolErr — convert repository error to MCP ToolResult (isError: true + spec message).
func toolErr(err error) mcp.ToolResult {
	msg := err.Error()
	if errors.Is(err, repository.ErrNotFound) {
		msg = "not found"
	} else if errors.Is(err, repository.ErrReadOnly) {
		msg = "read-only repository"
	} else if errors.Is(err, repository.ErrUnknownResult) {
		msg = "unknown result — retry with the same requestId"
	}
	return mcp.ToolResult{
		Content: []mcp.ToolContent{{Type: "text", Text: msg}},
		IsError: true,
	}
}

// registerFileTools — file_list, file_read, file_write.
func registerFileTools(m *mcp.MCP, repo repository.Repository, bus *events.Bus) {
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "file_list",
			Description: "List files in a directory (optional dir).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"dir": map[string]any{"type": "string", "description": "directory (default: root)"},
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Dir string `json:"dir"`
			}
			if len(args) > 0 {
				_ = json.Unmarshal(args, &a)
			}
			entries, err := repo.List(ctx, a.Dir)
			if err != nil {
				return toolErr(err), nil
			}
			b, _ := json.Marshal(entries)
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "file_read",
			Description: "Read a file by path.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"path"},
				"properties": map[string]any{
					"path": map[string]any{"type": "string"},
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Path string `json:"path"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Path == "" {
				return toolErr(fmt.Errorf("path is required")), nil
			}
			data, err := repo.Get(ctx, a.Path)
			if err != nil {
				return toolErr(err), nil
			}
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(data)}}}, nil
		},
	})
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "file_write",
			Description: "Write a file (path, content, requestId). Emits file event.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"path", "content", "requestId"},
				"properties": map[string]any{
					"path":      map[string]any{"type": "string"},
					"content":   map[string]any{"type": "string"},
					"requestId": map[string]any{"type": "string"},
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Path      string `json:"path"`
				Content   string `json:"content"`
				RequestID string `json:"requestId"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Path == "" || a.RequestID == "" {
				return toolErr(fmt.Errorf("path, content, requestId are required")), nil
			}
			if prev, ok := mcp.IdemGet(a.RequestID); ok {
				if prev.Status >= 400 {
					return toolErr(fmt.Errorf("idempotent replay: %d", prev.Status)), nil
				}
				return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: "ok (idempotent replay)"}}}, nil
			}
			err := repo.Save(ctx, a.Path, []byte(a.Content))
			if err != nil {
				status := http.StatusInternalServerError
				if errors.Is(err, repository.ErrReadOnly) {
					status = http.StatusMethodNotAllowed
				}
				mcp.IdemPut(a.RequestID, mcp.IdemResult{Status: status, Body: err.Error() + "\n"})
				return toolErr(err), nil
			}
			bus.Emit("file", map[string]any{"path": a.Path})
			mcp.IdemPut(a.RequestID, mcp.IdemResult{Status: http.StatusOK, Body: ""})
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: "ok"}}}, nil
		},
	})
}

// ensure events import
var _ = context.Background
