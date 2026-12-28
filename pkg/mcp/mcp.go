package mcp

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"sync"
)

// MCP — MCP server: tools registry (map) + JSON-RPC 2.0 handler.
// Tools — плагины (Register). Ядро не знает про конкретные tools.
type MCP struct {
	mu    sync.RWMutex
	tools map[string]Tool
	order []string
	opts  Options
	name  string
}

// New — создать MCP (name = serverInfo.name; version = opts.Version).
func New(opts Options, name string) *MCP {
	if name == "" {
		name = "goshell"
	}
	return &MCP{
		tools: make(map[string]Tool),
		opts:  opts,
		name:  name,
	}
}

// Register — добавить tool (плагин). Повторная регистрация — перезапись.
func (m *MCP) Register(t Tool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.tools[t.Name]; !ok {
		m.order = append(m.order, t.Name)
	}
	m.tools[t.Name] = t
}

// Tools — список tools (tools/list).
func (m *MCP) Tools() []ToolSpec {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]ToolSpec, 0, len(m.order))
	for _, name := range m.order {
		if t, ok := m.tools[name]; ok {
			out = append(out, t.ToolSpec)
		}
	}
	return out
}

// Handle — HTTP handler (POST /mcp): server/discover, tools/list, tools/call.
func (m *MCP) Handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var req Request
	if err := json.Unmarshal(body, &req); err != nil {
		m.writeErr(w, nil, -32700, "parse error: "+err.Error())
		return
	}
	switch req.Method {
	case "server/discover":
		m.writeResult(w, req.ID, map[string]any{
			"protocolVersion": ProtocolVersion,
			"serverInfo": map[string]any{
				"name":    m.name,
				"version": m.opts.Version,
			},
			"capabilities": map[string]any{
				"tools":        map[string]any{"listChanged": false},
				"experimental": map[string]any{"goshell": m.opts},
			},
		})
	case "tools/list":
		m.writeResult(w, req.ID, map[string]any{"tools": m.Tools()})
	case "tools/call":
		m.callTool(w, r, req)
	default:
		m.writeErr(w, req.ID, -32601, "method not found: "+req.Method)
	}
}

func (m *MCP) callTool(w http.ResponseWriter, r *http.Request, req Request) {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(req.Params, &p); err != nil {
		m.writeErr(w, req.ID, -32602, "invalid params: "+err.Error())
		return
	}
	m.mu.RLock()
	t, ok := m.tools[p.Name]
	m.mu.RUnlock()
	if !ok {
		m.writeErr(w, req.ID, -32602, "unknown tool: "+p.Name)
		return
	}
	res, err := t.Handler(r.Context(), p.Arguments)
	if err != nil {
		m.writeResult(w, req.ID, ToolResult{
			Content: []ToolContent{{Type: "text", Text: err.Error()}},
			IsError: true,
		})
		return
	}
	switch v := res.(type) {
	case ToolResult:
		m.writeResult(w, req.ID, v)
	case string:
		m.writeResult(w, req.ID, ToolResult{Content: []ToolContent{{Type: "text", Text: v}}})
	default:
		b, _ := json.Marshal(v)
		m.writeResult(w, req.ID, ToolResult{Content: []ToolContent{{Type: "text", Text: string(b)}}})
	}
}

func (m *MCP) writeErr(w http.ResponseWriter, id any, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{JSONRPC: "2.0", ID: id, Error: &Error{Code: code, Message: msg}})
}

func (m *MCP) writeResult(w http.ResponseWriter, id any, result any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Response{JSONRPC: "2.0", ID: id, Result: result})
}

// ensure context import (Tool.Handler)
var _ = context.Background
