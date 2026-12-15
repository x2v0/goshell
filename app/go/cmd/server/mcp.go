package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"sort"

	"github.com/x2v0/goshell/app/go/pkg/repository"
	"github.com/x2v0/goshell/app/go/pkg/repository/github"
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

func mcpTools(ghRepos map[string]*github.Repo, shCfg *shellCfg) []toolSpec {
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
		)
	}
	if shCfg != nil && shCfg.Allow {
		cmds := make([]string, 0, len(shCfg.AllowSet))
		for k := range shCfg.AllowSet {
			cmds = append(cmds, k)
		}
		sort.Strings(cmds)
		tools = append(tools, toolSpec{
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
		})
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

func mcpHandler(repo repository.Repository, bus *Bus, ghRepos map[string]*github.Repo, shCfg *shellCfg, opts Options) http.HandlerFunc {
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
			mcpResult(w, req.ID, map[string]any{"tools": mcpTools(ghRepos, shCfg)})
		case "tools/call":
			mcpToolCall(w, r, repo, bus, ghRepos, shCfg, req)
		default:
			mcpErr(w, req.ID, -32601, "method not found: "+req.Method)
		}
	}
}

func mcpToolCall(w http.ResponseWriter, r *http.Request, repo repository.Repository, bus *Bus, ghRepos map[string]*github.Repo, shCfg *shellCfg, req rpcRequest) {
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
	case "shell_exec":
		var a struct {
			Cmd     string   `json:"cmd"`
			Args    []string `json:"args"`
			Cwd     string   `json:"cwd"`
			Timeout float64  `json:"timeout"`
		}
		if err := json.Unmarshal(p.Arguments, &a); err != nil || a.Cmd == "" {
			mcpToolError(w, req.ID, fmt.Errorf("cmd is required"))
			return
		}
		if shCfg == nil {
			mcpToolError(w, req.ID, fmt.Errorf("shell disabled (use -allow-shell)"))
			return
		}
		var to time.Duration
		if a.Timeout > 0 {
			to = time.Duration(a.Timeout * float64(time.Second))
		}
		res, err := shellExec(ctx, shCfg, a.Cmd, a.Args, a.Cwd, to)
		if err != nil {
			mcpToolError(w, req.ID, err)
			return
		}
		b, _ := json.Marshal(res)
		mcpResult(w, req.ID, toolCallResult{Content: []toolContent{{Type: "text", Text: string(b)}}})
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
	default:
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

// ensure strings used (for future)
var _ = strings.TrimSpace
var _ = context.Background
