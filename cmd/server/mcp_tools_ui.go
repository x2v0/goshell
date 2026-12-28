package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/x2v0/goshell/pkg/mcp"
	webviewdbg "github.com/x2v0/webview-dbg"
)


// uiTimeout — parse optional "timeout" string from args (default 5s, max 30s).
func uiTimeout(args json.RawMessage) (time.Duration, error) {
	var a struct {
		Timeout string `json:"timeout"`
	}
	if len(args) > 0 {
		_ = json.Unmarshal(args, &a)
	}
	if a.Timeout == "" {
		return 5 * time.Second, nil
	}
	d, err := time.ParseDuration(a.Timeout)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("invalid timeout: %s", a.Timeout)
	}
	if d > 30*time.Second {
		d = 30 * time.Second
	}
	return d, nil
}

// registerUITools — 6 ui_* tools (WebView CDP via webview-dbg).
func registerUITools(m *mcp.MCP) {
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "ui_dom_html",
			Description: "Get WebView DOM HTML (document.documentElement.outerHTML) via webview-dbg CDP. Requires WebView on device.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"timeout": map[string]any{"type": "string", "description": "e.g. 5s (default), max 30s"},
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			tout, err := uiTimeout(args)
			if err != nil {
				return toolErr(err), nil
			}
			ctx2, cancel := context.WithTimeout(ctx, tout)
			defer cancel()
			out, err := webviewdbg.HTML(ctx2, os.Getpid())
			if err != nil {
				return toolErr(err), nil
			}
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: out}}}, nil
		},
	})
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "ui_dom_query",
			Description: "Query WebView DOM: querySelectorAll(selector) -> JSON array of outerHTML.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"selector"},
				"properties": map[string]any{
					"selector": map[string]any{"type": "string"},
					"timeout":  map[string]any{"type": "string"},
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Selector string `json:"selector"`
				Timeout  string `json:"timeout"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Selector == "" {
				return toolErr(fmt.Errorf("selector is required")), nil
			}
			tout, err := uiTimeout(args)
			if err != nil {
				return toolErr(err), nil
			}
			ctx2, cancel := context.WithTimeout(ctx, tout)
			defer cancel()
			out, err := webviewdbg.Query(ctx2, os.Getpid(), a.Selector)
			if err != nil {
				return toolErr(err), nil
			}
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: out}}}, nil
		},
	})
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "ui_js_eval",
			Description: "Evaluate JS expression in WebView (returns value as string/JSON).",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"code"},
				"properties": map[string]any{
					"code":    map[string]any{"type": "string"},
					"timeout": map[string]any{"type": "string"},
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Code    string `json:"code"`
				Timeout string `json:"timeout"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Code == "" {
				return toolErr(fmt.Errorf("code is required")), nil
			}
			tout, err := uiTimeout(args)
			if err != nil {
				return toolErr(err), nil
			}
			ctx2, cancel := context.WithTimeout(ctx, tout)
			defer cancel()
			out, err := webviewdbg.Eval(ctx2, os.Getpid(), a.Code)
			if err != nil {
				return toolErr(err), nil
			}
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: out}}}, nil
		},
	})
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "ui_click",
			Description: "Click element (selector) in WebView.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"selector"},
				"properties": map[string]any{
					"selector": map[string]any{"type": "string"},
					"timeout":  map[string]any{"type": "string"},
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Selector string `json:"selector"`
				Timeout  string `json:"timeout"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Selector == "" {
				return toolErr(fmt.Errorf("selector is required")), nil
			}
			tout, err := uiTimeout(args)
			if err != nil {
				return toolErr(err), nil
			}
			ctx2, cancel := context.WithTimeout(ctx, tout)
			defer cancel()
			out, err := webviewdbg.Click(ctx2, os.Getpid(), a.Selector)
			if err != nil {
				return toolErr(err), nil
			}
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: out}}}, nil
		},
	})
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "ui_type",
			Description: "Set element (selector).value = text + dispatch input event in WebView.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"selector", "text"},
				"properties": map[string]any{
					"selector": map[string]any{"type": "string"},
					"text":     map[string]any{"type": "string"},
					"timeout":  map[string]any{"type": "string"},
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Selector string `json:"selector"`
				Text     string `json:"text"`
				Timeout  string `json:"timeout"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Selector == "" {
				return toolErr(fmt.Errorf("selector is required")), nil
			}
			tout, err := uiTimeout(args)
			if err != nil {
				return toolErr(err), nil
			}
			ctx2, cancel := context.WithTimeout(ctx, tout)
			defer cancel()
			out, err := webviewdbg.Type(ctx2, os.Getpid(), a.Selector, a.Text)
			if err != nil {
				return toolErr(err), nil
			}
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: out}}}, nil
		},
	})
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "ui_screenshot_dom",
			Description: "Get WebView DOM tree (JSON) via window.__WEBVIEW_DBG__.domTree(depth).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"depth":   map[string]any{"type": "integer", "description": "default 3"},
					"timeout": map[string]any{"type": "string"},
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Depth   int    `json:"depth"`
				Timeout string `json:"timeout"`
			}
			if len(args) > 0 {
				_ = json.Unmarshal(args, &a)
			}
			if a.Depth <= 0 {
				a.Depth = 3
			}
			tout, err := uiTimeout(args)
			if err != nil {
				return toolErr(err), nil
			}
			ctx2, cancel := context.WithTimeout(ctx, tout)
			defer cancel()
			out, err := webviewdbg.DomTree(ctx2, os.Getpid(), a.Depth)
			if err != nil {
				return toolErr(err), nil
			}
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: out}}}, nil
		},
	})
}
