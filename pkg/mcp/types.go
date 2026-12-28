// Package mcp — MCP (JSON-RPC 2.0, stateless) core: Register + Handle.
// Tools — плагины (mcp.Register) — не зашиты в ядро (everything is plugin).
package mcp

import (
	"context"
	"encoding/json"
)

// ProtocolVersion — MCP protocol (stateless 2026-07-28).
const ProtocolVersion = "2026-07-28"

// Request — JSON-RPC 2.0 request.
type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// Error — JSON-RPC 2.0 error.
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Response — JSON-RPC 2.0 response.
type Response struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id"`
	Result  any    `json:"result,omitempty"`
	Error   *Error `json:"error,omitempty"`
}

// ToolSpec — MCP tool metadata (tools/list).
type ToolSpec struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Annotations map[string]any `json:"annotations,omitempty"`
}

// Tool — tool = metadata + handler (плагин).
type Tool struct {
	ToolSpec
	Handler func(ctx context.Context, args json.RawMessage) (any, error)
}

// ToolContent — content item (text).
type ToolContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// ToolResult — tools/call result.
type ToolResult struct {
	Content []ToolContent `json:"content"`
	IsError bool          `json:"isError,omitempty"`
}
