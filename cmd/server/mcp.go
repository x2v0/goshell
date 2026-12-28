package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"sort"

	"github.com/x2v0/goshell/pkg/events"
	"github.com/x2v0/goshell/pkg/repository"
	"github.com/x2v0/goshell/pkg/repository/github"
	"github.com/x2v0/goshell/pkg/android-api"
	webviewdbg "github.com/x2v0/webview-dbg"
)

const mcpProtocolVersion = "2026-07-28"

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type toolSpec struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Annotations map[string]any `json:"annotations,omitempty"`
}

type toolCallResult struct {
	Content []toolContent `json:"content"`
	IsError bool          `json:"isError,omitempty"`
}

type toolContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func mcpTools(ghRepos map[string]*github.Repo) []toolSpec {
	tools := []toolSpec{
		{
			Name:        "file_list",
			Description: "List files in a directory (optional dir).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"dir": map[string]any{"type": "string", "description": "directory (default: root)"},
				},
			},
		},
		{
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
		{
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
	}
	if len(ghRepos) > 0 {
		repos := make([]string, 0, len(ghRepos))
		for k := range ghRepos {
			repos = append(repos, k)
		}
		sort.Strings(repos)
		repoDesc := "GitHub repo (owner/repo). Available: " + strings.Join(repos, ", ")
		if len(repos) == 1 {
			repoDesc += ". Optional (default: the only one)."
		}
		tools = append(tools,
			toolSpec{
				Name:        "gh_list",
				Description: "List files in a GitHub repo (dir?, repo?).",
				InputSchema: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"dir":  map[string]any{"type": "string"},
						"repo": map[string]any{"type": "string", "description": repoDesc},
					},
				},
			},
			toolSpec{
				Name:        "gh_read",
				Description: "Read a file from GitHub (path, repo?).",
				InputSchema: map[string]any{
					"type":     "object",
					"required": []string{"path"},
					"properties": map[string]any{
						"path": map[string]any{"type": "string"},
						"repo": map[string]any{"type": "string", "description": repoDesc},
					},
				},
			},
			toolSpec{
				Name:        "gh_write",
				Description: "Commit a file to GitHub (path, content, requestId?, repo?).",
				InputSchema: map[string]any{
					"type":     "object",
					"required": []string{"path", "content"},
					"properties": map[string]any{
						"path":      map[string]any{"type": "string"},
						"content":   map[string]any{"type": "string"},
						"requestId": map[string]any{"type": "string"},
						"repo":      map[string]any{"type": "string", "description": repoDesc},
					},
				},
			},
			toolSpec{
				Name:        "gh_issue_list",
				Description: "List GitHub issues (state?, repo?).",
				InputSchema: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"state": map[string]any{"type": "string", "description": "open|closed|all"},
						"repo": map[string]any{"type": "string", "description": repoDesc},
					},
				},
			},
			toolSpec{
				Name:        "gh_issue_create",
				Description: "Create a GitHub issue (title, body?, labels?, repo?).",
				InputSchema: map[string]any{
					"type": "object",
					"required": []string{"title"},
					"properties": map[string]any{
						"title": map[string]any{"type": "string"},
						"body": map[string]any{"type": "string"},
						"labels": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
						"repo": map[string]any{"type": "string", "description": repoDesc},
					},
				},
			},
			toolSpec{
				Name:        "gh_pr_list",
				Description: "List GitHub pull requests (state?, repo?).",
				InputSchema: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"state": map[string]any{"type": "string", "description": "open|closed|all"},
						"repo": map[string]any{"type": "string", "description": repoDesc},
					},
				},
			},
			toolSpec{
				Name:        "gh_pr_create",
				Description: "Create a GitHub pull request (title, head, base?, body?, repo?).",
				InputSchema: map[string]any{
					"type": "object",
					"required": []string{"title", "head"},
					"properties": map[string]any{
						"title": map[string]any{"type": "string"},
						"head": map[string]any{"type": "string"},
						"base": map[string]any{"type": "string"},
						"body": map[string]any{"type": "string"},
						"repo": map[string]any{"type": "string", "description": repoDesc},
					},
				},
			},
			toolSpec{
				Name:        "gh_search_code",
				Description: "Search code in a GitHub repo (q, repo?).",
				InputSchema: map[string]any{
					"type": "object",
					"required": []string{"q"},
					"properties": map[string]any{
						"q": map[string]any{"type": "string"},
						"repo": map[string]any{"type": "string", "description": repoDesc},
					},
				},
			},
			toolSpec{
				Name:        "gh_graphql",
				Description: "Run a GitHub GraphQL query (query, variables?, repo?).",
				InputSchema: map[string]any{
					"type": "object",
					"required": []string{"query"},
					"properties": map[string]any{
						"query": map[string]any{"type": "string"},
						"variables": map[string]any{"type": "object"},
						"repo": map[string]any{"type": "string", "description": repoDesc},
					},
				},
			},
			toolSpec{
				Name:        "gh_raw",
				Description: "Raw GitHub REST call (method, path, body?, repo?).",
				InputSchema: map[string]any{
					"type": "object",
					"required": []string{"method", "path"},
					"properties": map[string]any{
						"method": map[string]any{"type": "string"},
						"path": map[string]any{"type": "string"},
						"body": map[string]any{"type": "string"},
						"repo": map[string]any{"type": "string", "description": repoDesc},
					},
				},
			},
			toolSpec{
				Name:        "gh_rate",
				Description: "GitHub rate limit (remaining, reset) — last X-RateLimit-* headers.",
				InputSchema: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"repo": map[string]any{"type": "string", "description": repoDesc},
					},
				},
			},
			toolSpec{
				Name:        "gh_release_list",
				Description: "List GitHub releases (repo?).",
				InputSchema: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"repo": map[string]any{"type": "string", "description": repoDesc},
					},
				},
			},
			toolSpec{
				Name:        "gh_release_get",
				Description: "Get a GitHub release by id (id, repo?).",
				InputSchema: map[string]any{
					"type":     "object",
					"required": []string{"id"},
					"properties": map[string]any{
						"id":   map[string]any{"type": "integer"},
						"repo": map[string]any{"type": "string", "description": repoDesc},
					},
				},
			},
			toolSpec{
				Name:        "gh_release_create",
				Description: "Create a GitHub release (tag, name?, body?, repo?).",
				InputSchema: map[string]any{
					"type":     "object",
					"required": []string{"tag"},
					"properties": map[string]any{
						"tag":  map[string]any{"type": "string"},
						"name": map[string]any{"type": "string"},
						"body": map[string]any{"type": "string"},
						"repo": map[string]any{"type": "string", "description": repoDesc},
					},
				},
			},
			toolSpec{
				Name:        "gh_commit_list",
				Description: "List GitHub commits (path?, limit?, repo?).",
				InputSchema: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path":  map[string]any{"type": "string"},
						"limit": map[string]any{"type": "integer", "description": "default 30, max 100"},
						"repo":  map[string]any{"type": "string", "description": repoDesc},
					},
				},
			},
			toolSpec{
				Name:        "gh_commit_get",
				Description: "Get a GitHub commit by sha (sha, repo?).",
				InputSchema: map[string]any{
					"type":     "object",
					"required": []string{"sha"},
					"properties": map[string]any{
						"sha":  map[string]any{"type": "string"},
						"repo": map[string]any{"type": "string", "description": repoDesc},
					},
				},
			},
			toolSpec{
				Name:        "gh_branch_list",
				Description: "List GitHub branches (repo?).",
				InputSchema: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"repo": map[string]any{"type": "string", "description": repoDesc},
					},
				},
			},
			toolSpec{
				Name:        "gh_branch_create",
				Description: "Create a GitHub branch (name, from?, repo?).",
				InputSchema: map[string]any{
					"type":     "object",
					"required": []string{"name"},
					"properties": map[string]any{
						"name": map[string]any{"type": "string"},
						"from": map[string]any{"type": "string", "description": "source branch (default: repo branch)"},
						"repo": map[string]any{"type": "string", "description": repoDesc},
					},
				},
			},
			toolSpec{
				Name:        "gh_file_delete",
				Description: "Delete a file from GitHub (path, message?, repo?).",
				Annotations: map[string]any{"destructiveHint": true},
				InputSchema: map[string]any{
					"type":     "object",
					"required": []string{"path"},
					"properties": map[string]any{
						"path":    map[string]any{"type": "string"},
						"message": map[string]any{"type": "string"},
						"repo":    map[string]any{"type": "string", "description": repoDesc},
					},
				},
			},
		)
	}
	tools = append(tools,
		toolSpec{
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
		toolSpec{
			Name:        "android_methods",
			Description: "List available Android API methods (65).",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		},
		toolSpec{
			Name:        "emit_event",
			Description: "Emit an event to the Bus (topic, data?).",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"topic"},
				"properties": map[string]any{
					"topic": map[string]any{"type": "string"},
					"data":  map[string]any{"description": "any JSON value"},
				},
			},
		},
		toolSpec{
			Name:        "wait_for_event",
			Description: "Wait for events on a topic (topic?, lastId?, timeout?). Returns {events: [...], timed_out: bool}.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"topic":   map[string]any{"type": "string", "description": "topic (default: *, wildcard)"},
					"lastId":  map[string]any{"type": "integer", "description": "replay from ring after this ID"},
					"timeout": map[string]any{"type": "string", "description": "e.g. 5s (default), max 30s"},
				},
			},
		},
		toolSpec{
			Name:        "ui_dom_html",
			Description: "Get WebView DOM HTML (document.documentElement.outerHTML) via webview-dbg CDP. Requires WebView on device.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"timeout": map[string]any{"type": "string", "description": "e.g. 5s (default), max 30s"},
				},
			},
		},
		toolSpec{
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
		toolSpec{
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
		toolSpec{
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
		toolSpec{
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
		toolSpec{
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
	)
	if mcpShellToolsFn != nil {
		tools = append(tools, mcpShellToolsFn(ghRepos)...)
	}
	if mcpMeshToolsFn != nil {
		tools = append(tools, mcpMeshToolsFn(ghRepos)...)
	}
	return tools
}

func mcpErr(w http.ResponseWriter, id any, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rpcResponse{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: code, Message: msg}})
}

func mcpResult(w http.ResponseWriter, id any, result any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rpcResponse{JSONRPC: "2.0", ID: id, Result: result})
}

func mcpHandler(repo repository.Repository, bus *events.Bus, ghRepos map[string]*github.Repo, opts Options, api *androidapi.API) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
		var req rpcRequest
		if err := json.Unmarshal(body, &req); err != nil {
			mcpErr(w, nil, -32700, "parse error: "+err.Error())
			return
		}
		switch req.Method {
		case "server/discover":
			mcpResult(w, req.ID, map[string]any{
				"protocolVersion": mcpProtocolVersion,
				"serverInfo": map[string]any{
					"name":    "goshell",
					"version": version,
				},
				"capabilities": map[string]any{
					"tools": map[string]any{"listChanged": false},
					"experimental": map[string]any{"goshell": opts},
				},
			})
		case "tools/list":
			mcpResult(w, req.ID, map[string]any{"tools": mcpTools(ghRepos)})
		case "tools/call":
			mcpToolCall(w, r, repo, bus, ghRepos, api, req)
		default:
			mcpErr(w, req.ID, -32601, "method not found: "+req.Method)
		}
	}
}

func mcpToolCall(w http.ResponseWriter, r *http.Request, repo repository.Repository, bus *events.Bus, ghRepos map[string]*github.Repo, api *androidapi.API, req rpcRequest) {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(req.Params, &p); err != nil {
		mcpErr(w, req.ID, -32602, "invalid params: "+err.Error())
		return
	}
	ctx := r.Context()
	switch p.Name {
	case "file_list":
		var a struct {
			Dir string `json:"dir"`
		}
		if len(p.Arguments) > 0 {
			_ = json.Unmarshal(p.Arguments, &a)
		}
		entries, err := repo.List(ctx, a.Dir)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		b, _ := json.Marshal(entries)
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
	case "file_read":
		var a struct {
			Path string `json:"path"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Path == "" {
			mcpToolError(w, req.ID, fmt.Errorf("path is required"))
			return
		}
		data, err := repo.Get(ctx, a.Path)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(data)}}})
	case "file_write":
		var a struct {
			Path      string `json:"path"`
			Content   string `json:"content"`
			RequestID string `json:"requestId"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Path == "" || a.RequestID == "" {
			mcpToolError(w, req.ID, fmt.Errorf("path, content, requestId are required"))
			return
		}
		if prev, ok := idemGet(a.RequestID); ok {
			if prev.status >= 400 {
				mcpToolError(w, req.ID, fmt.Errorf("idempotent replay: %d", prev.status))
				return
			}
			mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: "ok (idempotent replay)"}}})
			return
		}
		err := repo.Save(ctx, a.Path, []byte(a.Content))
		if err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, repository.ErrReadOnly) {
				status = http.StatusMethodNotAllowed
			}
			idemPut(a.RequestID, idemResult{status, err.Error() + "\n"})
			mcpToolError(w, req.ID, err)
			return
		}
		bus.Emit("file", map[string]any{"path": a.Path})
		idemPut(a.RequestID, idemResult{http.StatusOK, ""})
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: "ok"}}})
	case "gh_list":
		var a struct {
			Dir  string `json:"dir"`
			Repo string `json:"repo"`
		}
		if len(p.Arguments) > 0 {
			_ = json.Unmarshal(p.Arguments, &a)
		}
		gh, ok := resolveGHRepo(ghRepos, a.Repo)
		if !ok {
			mcpToolError(w, req.ID, fmt.Errorf("%s", ghRepoErr(ghRepos, a.Repo)))
			return
		}
		entries, err := gh.List(ctx, a.Dir)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		b, _ := json.Marshal(entries)
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
	case "gh_read":
		var a struct {
			Path string `json:"path"`
			Repo string `json:"repo"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Path == "" {
			mcpToolError(w, req.ID, fmt.Errorf("path is required"))
			return
		}
		gh, ok := resolveGHRepo(ghRepos, a.Repo)
		if !ok {
			mcpToolError(w, req.ID, fmt.Errorf("%s", ghRepoErr(ghRepos, a.Repo)))
			return
		}
		data, err := gh.Get(ctx, a.Path)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(data)}}})
	case "gh_write":
		var a struct {
			Path      string `json:"path"`
			Content   string `json:"content"`
			RequestID string `json:"requestId"`
			Repo      string `json:"repo"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Path == "" {
			mcpToolError(w, req.ID, fmt.Errorf("path, content are required"))
			return
		}
		gh, ok := resolveGHRepo(ghRepos, a.Repo)
		if !ok {
			mcpToolError(w, req.ID, fmt.Errorf("%s", ghRepoErr(ghRepos, a.Repo)))
			return
		}
		if a.RequestID != "" {
			if prev, ok := idemGet(a.RequestID); ok {
				if prev.status >= 400 {
					mcpToolError(w, req.ID, fmt.Errorf("idempotent replay: %d", prev.status))
					return
				}
				mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: "ok (idempotent replay)"}}})
				return
			}
		}
		err := gh.Save(ctx, a.Path, []byte(a.Content))
		if err != nil {
			if a.RequestID != "" {
				status := http.StatusInternalServerError
				if errors.Is(err, repository.ErrReadOnly) {
					status = http.StatusMethodNotAllowed
				}
				idemPut(a.RequestID, idemResult{status, err.Error() + "\n"})
			}
			mcpToolError(w, req.ID, err)
			return
		}
		if a.RequestID != "" {
			idemPut(a.RequestID, idemResult{http.StatusOK, ""})
		}
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: "ok"}}})

	case "gh_issue_list":
		var a struct {
			State string `json:"state"`
			Repo  string `json:"repo"`
		}
		if len(p.Arguments) > 0 {
			_ = json.Unmarshal(p.Arguments, &a)
		}
		gh, ok := resolveGHRepo(ghRepos, a.Repo)
		if !ok {
			mcpToolError(w, req.ID, fmt.Errorf("%s", ghRepoErr(ghRepos, a.Repo)))
			return
		}
		issues, err := gh.ListIssues(ctx, a.State)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		b, _ := json.Marshal(issues)
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
	case "gh_issue_create":
		var a struct {
			Title  string   `json:"title"`
			Body   string   `json:"body"`
			Labels []string `json:"labels"`
			Repo   string   `json:"repo"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Title == "" {
			mcpToolError(w, req.ID, fmt.Errorf("title is required"))
			return
		}
		gh, ok := resolveGHRepo(ghRepos, a.Repo)
		if !ok {
			mcpToolError(w, req.ID, fmt.Errorf("%s", ghRepoErr(ghRepos, a.Repo)))
			return
		}
		is, err := gh.CreateIssue(ctx, a.Title, a.Body, a.Labels)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		b, _ := json.Marshal(is)
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
	case "gh_pr_list":
		var a struct {
			State string `json:"state"`
			Repo  string `json:"repo"`
		}
		if len(p.Arguments) > 0 {
			_ = json.Unmarshal(p.Arguments, &a)
		}
		gh, ok := resolveGHRepo(ghRepos, a.Repo)
		if !ok {
			mcpToolError(w, req.ID, fmt.Errorf("%s", ghRepoErr(ghRepos, a.Repo)))
			return
		}
		prs, err := gh.ListPRs(ctx, a.State)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		b, _ := json.Marshal(prs)
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
	case "gh_pr_create":
		var a struct {
			Title string `json:"title"`
			Head  string `json:"head"`
			Base  string `json:"base"`
			Body  string `json:"body"`
			Repo  string `json:"repo"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Title == "" || a.Head == "" {
			mcpToolError(w, req.ID, fmt.Errorf("title, head are required"))
			return
		}
		gh, ok := resolveGHRepo(ghRepos, a.Repo)
		if !ok {
			mcpToolError(w, req.ID, fmt.Errorf("%s", ghRepoErr(ghRepos, a.Repo)))
			return
		}
		pr, err := gh.CreatePR(ctx, a.Title, a.Head, a.Base, a.Body)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		b, _ := json.Marshal(pr)
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
	case "gh_search_code":
		var a struct {
			Q    string `json:"q"`
			Repo string `json:"repo"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Q == "" {
			mcpToolError(w, req.ID, fmt.Errorf("q is required"))
			return
		}
		gh, ok := resolveGHRepo(ghRepos, a.Repo)
		if !ok {
			mcpToolError(w, req.ID, fmt.Errorf("%s", ghRepoErr(ghRepos, a.Repo)))
			return
		}
		sr, err := gh.SearchCode(ctx, a.Q)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		b, _ := json.Marshal(sr)
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
	case "gh_graphql":
		var a struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
			Repo      string         `json:"repo"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Query == "" {
			mcpToolError(w, req.ID, fmt.Errorf("query is required"))
			return
		}
		gh, ok := resolveGHRepo(ghRepos, a.Repo)
		if !ok {
			mcpToolError(w, req.ID, fmt.Errorf("%s", ghRepoErr(ghRepos, a.Repo)))
			return
		}
		data, err := gh.GraphQL(ctx, a.Query, a.Variables)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(data)}}})
	case "gh_raw":
		var a struct {
			Method string `json:"method"`
			Path   string `json:"path"`
			Body   string `json:"body"`
			Repo   string `json:"repo"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Method == "" || a.Path == "" {
			mcpToolError(w, req.ID, fmt.Errorf("method, path are required"))
			return
		}
		gh, ok := resolveGHRepo(ghRepos, a.Repo)
		if !ok {
			mcpToolError(w, req.ID, fmt.Errorf("%s", ghRepoErr(ghRepos, a.Repo)))
			return
		}
		var bodyBytes []byte
		if a.Body != "" {
			bodyBytes = []byte(a.Body)
		}
		rep, code, err := gh.Raw(ctx, a.Method, a.Path, bodyBytes)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		if code >= 400 {
			mcpToolError(w, req.ID, fmt.Errorf("gh_raw: %d %s", code, strings.TrimSpace(string(rep))))
			return
		}
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(rep)}}})
	case "gh_rate":
		var a struct {
			Repo string `json:"repo"`
		}
		if len(p.Arguments) > 0 {
			_ = json.Unmarshal(p.Arguments, &a)
		}
		gh, ok := resolveGHRepo(ghRepos, a.Repo)
		if !ok {
			mcpToolError(w, req.ID, fmt.Errorf("%s", ghRepoErr(ghRepos, a.Repo)))
			return
		}
		rem, reset := gh.RateLimit()
		out := map[string]any{"remaining": rem}
		if !reset.IsZero() {
			out["reset"] = reset.UTC().Format(time.RFC3339)
		}
		b, _ := json.Marshal(out)
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
	case "gh_release_list":
		var a struct {
			Repo string `json:"repo"`
		}
		if len(p.Arguments) > 0 {
			_ = json.Unmarshal(p.Arguments, &a)
		}
		gh, ok := resolveGHRepo(ghRepos, a.Repo)
		if !ok {
			mcpToolError(w, req.ID, fmt.Errorf("%s", ghRepoErr(ghRepos, a.Repo)))
			return
		}
		rels, err := gh.ListReleases(ctx)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		b, _ := json.Marshal(rels)
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
	case "gh_release_get":
		var a struct {
			ID   int    `json:"id"`
			Repo string `json:"repo"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.ID == 0 {
			mcpToolError(w, req.ID, fmt.Errorf("id is required"))
			return
		}
		gh, ok := resolveGHRepo(ghRepos, a.Repo)
		if !ok {
			mcpToolError(w, req.ID, fmt.Errorf("%s", ghRepoErr(ghRepos, a.Repo)))
			return
		}
		rel, err := gh.GetRelease(ctx, a.ID)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		b, _ := json.Marshal(rel)
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
	case "gh_release_create":
		var a struct {
			Tag  string `json:"tag"`
			Name string `json:"name"`
			Body string `json:"body"`
			Repo string `json:"repo"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Tag == "" {
			mcpToolError(w, req.ID, fmt.Errorf("tag is required"))
			return
		}
		gh, ok := resolveGHRepo(ghRepos, a.Repo)
		if !ok {
			mcpToolError(w, req.ID, fmt.Errorf("%s", ghRepoErr(ghRepos, a.Repo)))
			return
		}
		rel, err := gh.CreateRelease(ctx, a.Tag, a.Name, a.Body)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		b, _ := json.Marshal(rel)
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
	case "gh_commit_list":
		var a struct {
			Path  string `json:"path"`
			Limit int    `json:"limit"`
			Repo  string `json:"repo"`
		}
		if len(p.Arguments) > 0 {
			_ = json.Unmarshal(p.Arguments, &a)
		}
		gh, ok := resolveGHRepo(ghRepos, a.Repo)
		if !ok {
			mcpToolError(w, req.ID, fmt.Errorf("%s", ghRepoErr(ghRepos, a.Repo)))
			return
		}
		commits, err := gh.ListCommits(ctx, a.Path, a.Limit)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		b, _ := json.Marshal(commits)
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
	case "gh_commit_get":
		var a struct {
			SHA  string `json:"sha"`
			Repo string `json:"repo"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.SHA == "" {
			mcpToolError(w, req.ID, fmt.Errorf("sha is required"))
			return
		}
		gh, ok := resolveGHRepo(ghRepos, a.Repo)
		if !ok {
			mcpToolError(w, req.ID, fmt.Errorf("%s", ghRepoErr(ghRepos, a.Repo)))
			return
		}
		c, err := gh.GetCommit(ctx, a.SHA)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		b, _ := json.Marshal(c)
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
	case "gh_branch_list":
		var a struct {
			Repo string `json:"repo"`
		}
		if len(p.Arguments) > 0 {
			_ = json.Unmarshal(p.Arguments, &a)
		}
		gh, ok := resolveGHRepo(ghRepos, a.Repo)
		if !ok {
			mcpToolError(w, req.ID, fmt.Errorf("%s", ghRepoErr(ghRepos, a.Repo)))
			return
		}
		branches, err := gh.ListBranches(ctx)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		b, _ := json.Marshal(branches)
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
	case "gh_branch_create":
		var a struct {
			Name string `json:"name"`
			From string `json:"from"`
			Repo string `json:"repo"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Name == "" {
			mcpToolError(w, req.ID, fmt.Errorf("name is required"))
			return
		}
		gh, ok := resolveGHRepo(ghRepos, a.Repo)
		if !ok {
			mcpToolError(w, req.ID, fmt.Errorf("%s", ghRepoErr(ghRepos, a.Repo)))
			return
		}
		br, err := gh.CreateBranch(ctx, a.Name, a.From)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		b, _ := json.Marshal(br)
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
	case "gh_file_delete":
		var a struct {
			Path    string `json:"path"`
			Message string `json:"message"`
			Repo    string `json:"repo"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Path == "" {
			mcpToolError(w, req.ID, fmt.Errorf("path is required"))
			return
		}
		gh, ok := resolveGHRepo(ghRepos, a.Repo)
		if !ok {
			mcpToolError(w, req.ID, fmt.Errorf("%s", ghRepoErr(ghRepos, a.Repo)))
			return
		}
		if err := gh.DeleteFile(ctx, a.Path, a.Message); err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: "ok"}}})
	case "android":
		var a struct {
			Method string         `json:"method"`
			Params map[string]any `json:"params"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Method == "" {
			mcpToolError(w, req.ID, fmt.Errorf("method is required"))
			return
		}
		data, err := api.Call(ctx, a.Method, a.Params)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(data)}}})
	case "android_methods":
		b, _ := json.Marshal(androidapi.Methods())
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
	case "emit_event":
		var a struct {
			Topic string `json:"topic"`
			Data  any    `json:"data"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Topic == "" {
			mcpToolError(w, req.ID, fmt.Errorf("topic is required"))
			return
		}
		ev := bus.Emit(a.Topic, a.Data)
		b, _ := json.Marshal(ev)
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
	case "wait_for_event":
		var a struct {
			Topic   string `json:"topic"`
			LastID  int64  `json:"lastId"`
			Timeout string `json:"timeout"`
		}
		if len(p.Arguments) > 0 {
			_ = json.Unmarshal(p.Arguments, &a)
		}
		if a.Topic == "" {
			a.Topic = "*"
		}
		timeout := 5 * time.Second
		if a.Timeout != "" {
			d, err := time.ParseDuration(a.Timeout)
			if err != nil || d <= 0 {
				mcpToolError(w, req.ID, fmt.Errorf("invalid timeout: %s", a.Timeout))
				return
			}
			if d > 30*time.Second {
				d = 30 * time.Second
			}
			timeout = d
		}
		ch, unsub := bus.Subscribe([]string{a.Topic}, a.LastID)
		defer unsub()
		wctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		evs := []events.Event{}
		timedOut := false
	loop:
		for {
			select {
			case e := <-ch:
				evs = append(evs, e)
				for {
					select {
					case e := <-ch:
						evs = append(evs, e)
						if len(evs) >= 100 {
							break loop
						}
					default:
						break loop
					}
				}
			case <-wctx.Done():
				timedOut = true
				break loop
			}
		}
		b, _ := json.Marshal(map[string]any{"events": evs, "timed_out": timedOut})
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
	case "ui_dom_html":
		tout, err := uiTimeout(p.Arguments)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		ctx2, cancel := context.WithTimeout(ctx, tout)
		defer cancel()
		out, err := webviewdbg.HTML(ctx2, os.Getpid())
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: out}}})
	case "ui_dom_query":
		var a struct {
			Selector string `json:"selector"`
			Timeout  string `json:"timeout"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Selector == "" {
			mcpToolError(w, req.ID, fmt.Errorf("selector is required"))
			return
		}
		tout, err := uiTimeout(p.Arguments)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		ctx2, cancel := context.WithTimeout(ctx, tout)
		defer cancel()
		out, err := webviewdbg.Query(ctx2, os.Getpid(), a.Selector)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: out}}})
	case "ui_js_eval":
		var a struct {
			Code    string `json:"code"`
			Timeout string `json:"timeout"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Code == "" {
			mcpToolError(w, req.ID, fmt.Errorf("code is required"))
			return
		}
		tout, err := uiTimeout(p.Arguments)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		ctx2, cancel := context.WithTimeout(ctx, tout)
		defer cancel()
		out, err := webviewdbg.Eval(ctx2, os.Getpid(), a.Code)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: out}}})
	case "ui_click":
		var a struct {
			Selector string `json:"selector"`
			Timeout  string `json:"timeout"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Selector == "" {
			mcpToolError(w, req.ID, fmt.Errorf("selector is required"))
			return
		}
		tout, err := uiTimeout(p.Arguments)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		ctx2, cancel := context.WithTimeout(ctx, tout)
		defer cancel()
		out, err := webviewdbg.Click(ctx2, os.Getpid(), a.Selector)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: out}}})
	case "ui_type":
		var a struct {
			Selector string `json:"selector"`
			Text     string `json:"text"`
			Timeout  string `json:"timeout"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Selector == "" {
			mcpToolError(w, req.ID, fmt.Errorf("selector is required"))
			return
		}
		tout, err := uiTimeout(p.Arguments)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		ctx2, cancel := context.WithTimeout(ctx, tout)
		defer cancel()
		out, err := webviewdbg.Type(ctx2, os.Getpid(), a.Selector, a.Text)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: out}}})
	case "ui_screenshot_dom":
		var a struct {
			Depth   int    `json:"depth"`
			Timeout string `json:"timeout"`
		}
		if len(p.Arguments) > 0 {
			_ = json.Unmarshal(p.Arguments, &a)
		}
		if a.Depth <= 0 {
			a.Depth = 3
		}
		tout, err := uiTimeout(p.Arguments)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		ctx2, cancel := context.WithTimeout(ctx, tout)
		defer cancel()
		out, err := webviewdbg.DomTree(ctx2, os.Getpid(), a.Depth)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: out}}})
	default:
		if mcpShellCallFn != nil && mcpShellCallFn(ctx, w, req) {
			return
		}
		if mcpMeshCallFn != nil && mcpMeshCallFn(ctx, w, req) {
			return
		}
		mcpErr(w, req.ID, -32602, "unknown tool: "+p.Name)
	}
}

func resolveGHRepo(ghRepos map[string]*github.Repo, name string) (*github.Repo, bool) {
	if len(ghRepos) == 0 {
		return nil, false
	}
	if name == "" {
		if len(ghRepos) == 1 {
			for _, r := range ghRepos {
				return r, true
			}
		}
		return nil, false
	}
	r, ok := ghRepos[name]
	return r, ok
}

func ghRepoErr(ghRepos map[string]*github.Repo, name string) string {
	if len(ghRepos) == 0 {
		return "github not configured (use -gh owner/repo,...)"
	}
	repos := make([]string, 0, len(ghRepos))
	for k := range ghRepos {
		repos = append(repos, k)
	}
	sort.Strings(repos)
	if name == "" {
		return "repo required (multiple configured: " + strings.Join(repos, ", ") + ")"
	}
	return "unknown repo: " + name + " (available: " + strings.Join(repos, ", ") + ")"
}

func mcpToolError(w http.ResponseWriter, id any, err error) {
	msg := err.Error()
	if errors.Is(err, repository.ErrNotFound) {
		msg = "not found"
	} else if errors.Is(err, repository.ErrReadOnly) {
		msg = "read-only repository"
	} else if errors.Is(err, repository.ErrUnknownResult) {
		msg = "unknown result — retry with the same requestId"
	}
	mcpResult(w, id, toolCallResult{Content: []toolContent{{Type: "text", Text: msg}}, IsError: true})
}

// mcpShellToolsFn — hook для shell_exec (устанавливается в mcp_shell.go под //go:build rw).
// nil в RO-сборке → shell_exec не появляется в tools/list.
// initMCPShellFn — hook для инициализации shell hooks (устанавливается в mcp_shell.go под //go:build rw).
// nil в RO-сборке → shell_exec не активируется.
var initMCPShellFn func(*shellCfg)

var mcpShellToolsFn func(ghRepos map[string]*github.Repo) []toolSpec

// mcpShellCallFn — hook для обработки tools/call с именем shell_exec (rw only).
// nil в RO → default ветка mcpErr "unknown tool".
var mcpShellCallFn func(ctx context.Context, w http.ResponseWriter, req rpcRequest) bool

// mcpMeshToolsFn — hook для mesh_* (устанавливается в mesh_sick.go под //go:build sick).
// nil в RO/webRO/webRW → mesh_* не появляются в tools/list.
var mcpMeshToolsFn func(ghRepos map[string]*github.Repo) []toolSpec

// mcpMeshCallFn — hook для обработки tools/call с именем mesh_* (sick only).
var mcpMeshCallFn func(ctx context.Context, w http.ResponseWriter, req rpcRequest) bool

// initMCPMeshFn — hook для инициализации mesh hooks (set в mesh_sick.go под //go:build sick).
var initMCPMeshFn func()

// ensure strings used (for future)
var _ = strings.TrimSpace
var _ = context.Background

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
