package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/x2v0/goshell/pkg/android-api"
	"github.com/x2v0/goshell/pkg/mcp"
)

// registerAndroidTools — android, android_methods (71 methods via JSON-RPC).
func registerAndroidTools(m *mcp.MCP, api *androidapi.API) {
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "android",
			Description: "Call an Android API method (batteryStatus, wifiInfo, smsList, cameraPhoto, ...). 65 methods via android_methods.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"method"},
				"properties": map[string]any{
					"method": map[string]any{"type": "string"},
					"params": map[string]any{"type": "object"},
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Method string         `json:"method"`
				Params map[string]any `json:"params"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Method == "" {
				return toolErr(fmt.Errorf("method is required")), nil
			}
			data, err := api.Call(ctx, a.Method, a.Params)
			if err != nil {
				return toolErr(err), nil
			}
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(data)}}}, nil
		},
	})
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "android_methods",
			Description: "List available Android API methods (65).",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			b, _ := json.Marshal(androidapi.Methods())
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})
}
