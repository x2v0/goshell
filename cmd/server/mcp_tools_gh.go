package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/x2v0/goshell/pkg/mcp"
	"github.com/x2v0/goshell/pkg/repository"
	"github.com/x2v0/goshell/pkg/repository/github"
)

func ghResolve(ghRepos map[string]*github.Repo, name string) (*github.Repo, bool) {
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

func ghErrMsg(ghRepos map[string]*github.Repo, name string) string {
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

// registerGHTools — 19 gh_* tools (если ghRepos не пуст).
func registerGHTools(m *mcp.MCP, ghRepos map[string]*github.Repo) {
	if len(ghRepos) == 0 {
		return
	}
	repos := make([]string, 0, len(ghRepos))
	for k := range ghRepos {
		repos = append(repos, k)
	}
	sort.Strings(repos)
	repoDesc := "GitHub repo (owner/repo). Available: " + strings.Join(repos, ", ")
	if len(repos) == 1 {
		repoDesc += ". Optional (default: the only one)."
	}
	repoProp := map[string]any{"type": "string", "description": repoDesc}

	// helper: resolve + error
	ghErr := func(id any, name string) (any, error) {
		return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, name))), nil
	}
	_ = ghErr

	// gh_list
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "gh_list",
			Description: "List files in a GitHub repo (dir?, repo?).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"dir":  map[string]any{"type": "string"},
					"repo": repoProp,
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Dir  string `json:"dir"`
				Repo string `json:"repo"`
			}
			if len(args) > 0 {
				_ = json.Unmarshal(args, &a)
			}
			gh, ok := ghResolve(ghRepos, a.Repo)
			if !ok {
				return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, a.Repo))), nil
			}
			entries, err := gh.List(ctx, a.Dir)
			if err != nil {
				return toolErr(err), nil
			}
			b, _ := json.Marshal(entries)
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})

	// gh_read
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "gh_read",
			Description: "Read a file from GitHub (path, repo?).",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"path"},
				"properties": map[string]any{
					"path": map[string]any{"type": "string"},
					"repo": repoProp,
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Path string `json:"path"`
				Repo string `json:"repo"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Path == "" {
				return toolErr(fmt.Errorf("path is required")), nil
			}
			gh, ok := ghResolve(ghRepos, a.Repo)
			if !ok {
				return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, a.Repo))), nil
			}
			data, err := gh.Get(ctx, a.Path)
			if err != nil {
				return toolErr(err), nil
			}
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(data)}}}, nil
		},
	})

	// gh_write
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "gh_write",
			Description: "Commit a file to GitHub (path, content, requestId?, repo?).",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"path", "content"},
				"properties": map[string]any{
					"path":      map[string]any{"type": "string"},
					"content":   map[string]any{"type": "string"},
					"requestId": map[string]any{"type": "string"},
					"repo":      repoProp,
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Path      string `json:"path"`
				Content   string `json:"content"`
				RequestID string `json:"requestId"`
				Repo      string `json:"repo"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Path == "" {
				return toolErr(fmt.Errorf("path, content are required")), nil
			}
			gh, ok := ghResolve(ghRepos, a.Repo)
			if !ok {
				return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, a.Repo))), nil
			}
			if a.RequestID != "" {
				if prev, ok := mcp.IdemGet(a.RequestID); ok {
					if prev.Status >= 400 {
						return toolErr(fmt.Errorf("idempotent replay: %d", prev.Status)), nil
					}
					return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: "ok (idempotent replay)"}}}, nil
				}
			}
			err := gh.Save(ctx, a.Path, []byte(a.Content))
			if err != nil {
				if a.RequestID != "" {
					status := http.StatusInternalServerError
					if errors.Is(err, repository.ErrReadOnly) {
						status = http.StatusMethodNotAllowed
					}
					mcp.IdemPut(a.RequestID, mcp.IdemResult{Status: status, Body: err.Error() + "\n"})
				}
				return toolErr(err), nil
			}
			if a.RequestID != "" {
				mcp.IdemPut(a.RequestID, mcp.IdemResult{Status: http.StatusOK, Body: ""})
			}
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: "ok"}}}, nil
		},
	})

	// gh_issue_list
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "gh_issue_list",
			Description: "List GitHub issues (state?, repo?).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"state": map[string]any{"type": "string", "description": "open|closed|all"},
					"repo":  repoProp,
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				State string `json:"state"`
				Repo  string `json:"repo"`
			}
			if len(args) > 0 {
				_ = json.Unmarshal(args, &a)
			}
			gh, ok := ghResolve(ghRepos, a.Repo)
			if !ok {
				return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, a.Repo))), nil
			}
			issues, err := gh.ListIssues(ctx, a.State)
			if err != nil {
				return toolErr(err), nil
			}
			b, _ := json.Marshal(issues)
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})

	// gh_issue_create
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "gh_issue_create",
			Description: "Create a GitHub issue (title, body?, labels?, repo?).",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"title"},
				"properties": map[string]any{
					"title":  map[string]any{"type": "string"},
					"body":   map[string]any{"type": "string"},
					"labels": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
					"repo":   repoProp,
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Title  string   `json:"title"`
				Body   string   `json:"body"`
				Labels []string `json:"labels"`
				Repo   string   `json:"repo"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Title == "" {
				return toolErr(fmt.Errorf("title is required")), nil
			}
			gh, ok := ghResolve(ghRepos, a.Repo)
			if !ok {
				return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, a.Repo))), nil
			}
			is, err := gh.CreateIssue(ctx, a.Title, a.Body, a.Labels)
			if err != nil {
				return toolErr(err), nil
			}
			b, _ := json.Marshal(is)
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})

	// gh_pr_list
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "gh_pr_list",
			Description: "List GitHub pull requests (state?, repo?).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"state": map[string]any{"type": "string", "description": "open|closed|all"},
					"repo":  repoProp,
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				State string `json:"state"`
				Repo  string `json:"repo"`
			}
			if len(args) > 0 {
				_ = json.Unmarshal(args, &a)
			}
			gh, ok := ghResolve(ghRepos, a.Repo)
			if !ok {
				return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, a.Repo))), nil
			}
			prs, err := gh.ListPRs(ctx, a.State)
			if err != nil {
				return toolErr(err), nil
			}
			b, _ := json.Marshal(prs)
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})

	// gh_pr_create
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "gh_pr_create",
			Description: "Create a GitHub pull request (title, head, base?, body?, repo?).",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"title", "head"},
				"properties": map[string]any{
					"title": map[string]any{"type": "string"},
					"head":  map[string]any{"type": "string"},
					"base":  map[string]any{"type": "string"},
					"body":  map[string]any{"type": "string"},
					"repo":  repoProp,
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Title string `json:"title"`
				Head  string `json:"head"`
				Base  string `json:"base"`
				Body  string `json:"body"`
				Repo  string `json:"repo"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Title == "" || a.Head == "" {
				return toolErr(fmt.Errorf("title, head are required")), nil
			}
			gh, ok := ghResolve(ghRepos, a.Repo)
			if !ok {
				return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, a.Repo))), nil
			}
			pr, err := gh.CreatePR(ctx, a.Title, a.Head, a.Base, a.Body)
			if err != nil {
				return toolErr(err), nil
			}
			b, _ := json.Marshal(pr)
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})

	// gh_search_code
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "gh_search_code",
			Description: "Search code in a GitHub repo (q, repo?).",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"q"},
				"properties": map[string]any{
					"q":    map[string]any{"type": "string"},
					"repo": repoProp,
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Q    string `json:"q"`
				Repo string `json:"repo"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Q == "" {
				return toolErr(fmt.Errorf("q is required")), nil
			}
			gh, ok := ghResolve(ghRepos, a.Repo)
			if !ok {
				return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, a.Repo))), nil
			}
			sr, err := gh.SearchCode(ctx, a.Q)
			if err != nil {
				return toolErr(err), nil
			}
			b, _ := json.Marshal(sr)
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})

	// gh_graphql
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "gh_graphql",
			Description: "Run a GitHub GraphQL query (query, variables?, repo?).",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"query"},
				"properties": map[string]any{
					"query":     map[string]any{"type": "string"},
					"variables": map[string]any{"type": "object"},
					"repo":      repoProp,
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Query     string         `json:"query"`
				Variables map[string]any `json:"variables"`
				Repo      string         `json:"repo"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Query == "" {
				return toolErr(fmt.Errorf("query is required")), nil
			}
			gh, ok := ghResolve(ghRepos, a.Repo)
			if !ok {
				return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, a.Repo))), nil
			}
			data, err := gh.GraphQL(ctx, a.Query, a.Variables)
			if err != nil {
				return toolErr(err), nil
			}
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(data)}}}, nil
		},
	})

	// gh_raw
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "gh_raw",
			Description: "Raw GitHub REST call (method, path, body?, repo?).",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"method", "path"},
				"properties": map[string]any{
					"method": map[string]any{"type": "string"},
					"path":   map[string]any{"type": "string"},
					"body":   map[string]any{"type": "string"},
					"repo":   repoProp,
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Method string `json:"method"`
				Path   string `json:"path"`
				Body   string `json:"body"`
				Repo   string `json:"repo"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Method == "" || a.Path == "" {
				return toolErr(fmt.Errorf("method, path are required")), nil
			}
			gh, ok := ghResolve(ghRepos, a.Repo)
			if !ok {
				return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, a.Repo))), nil
			}
			var bodyBytes []byte
			if a.Body != "" {
				bodyBytes = []byte(a.Body)
			}
			rep, code, err := gh.Raw(ctx, a.Method, a.Path, bodyBytes)
			if err != nil {
				return toolErr(err), nil
			}
			if code >= 400 {
				return toolErr(fmt.Errorf("gh_raw: %d %s", code, strings.TrimSpace(string(rep)))), nil
			}
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(rep)}}}, nil
		},
	})

	// gh_rate
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "gh_rate",
			Description: "GitHub rate limit (remaining, reset) — last X-RateLimit-* headers.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"repo": repoProp,
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Repo string `json:"repo"`
			}
			if len(args) > 0 {
				_ = json.Unmarshal(args, &a)
			}
			gh, ok := ghResolve(ghRepos, a.Repo)
			if !ok {
				return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, a.Repo))), nil
			}
			rem, reset := gh.RateLimit()
			out := map[string]any{"remaining": rem}
			if !reset.IsZero() {
				out["reset"] = reset.UTC().Format(time.RFC3339)
			}
			b, _ := json.Marshal(out)
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})

	// gh_release_list
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "gh_release_list",
			Description: "List GitHub releases (repo?).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"repo": repoProp,
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Repo string `json:"repo"`
			}
			if len(args) > 0 {
				_ = json.Unmarshal(args, &a)
			}
			gh, ok := ghResolve(ghRepos, a.Repo)
			if !ok {
				return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, a.Repo))), nil
			}
			rels, err := gh.ListReleases(ctx)
			if err != nil {
				return toolErr(err), nil
			}
			b, _ := json.Marshal(rels)
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})

	// gh_release_get
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "gh_release_get",
			Description: "Get a GitHub release by id (id, repo?).",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"id"},
				"properties": map[string]any{
					"id":   map[string]any{"type": "integer"},
					"repo": repoProp,
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				ID   int    `json:"id"`
				Repo string `json:"repo"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.ID == 0 {
				return toolErr(fmt.Errorf("id is required")), nil
			}
			gh, ok := ghResolve(ghRepos, a.Repo)
			if !ok {
				return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, a.Repo))), nil
			}
			rel, err := gh.GetRelease(ctx, a.ID)
			if err != nil {
				return toolErr(err), nil
			}
			b, _ := json.Marshal(rel)
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})

	// gh_release_create
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "gh_release_create",
			Description: "Create a GitHub release (tag, name?, body?, repo?).",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"tag"},
				"properties": map[string]any{
					"tag":  map[string]any{"type": "string"},
					"name": map[string]any{"type": "string"},
					"body": map[string]any{"type": "string"},
					"repo": repoProp,
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Tag  string `json:"tag"`
				Name string `json:"name"`
				Body string `json:"body"`
				Repo string `json:"repo"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Tag == "" {
				return toolErr(fmt.Errorf("tag is required")), nil
			}
			gh, ok := ghResolve(ghRepos, a.Repo)
			if !ok {
				return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, a.Repo))), nil
			}
			rel, err := gh.CreateRelease(ctx, a.Tag, a.Name, a.Body)
			if err != nil {
				return toolErr(err), nil
			}
			b, _ := json.Marshal(rel)
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})

	// gh_commit_list
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "gh_commit_list",
			Description: "List GitHub commits (path?, limit?, repo?).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path":  map[string]any{"type": "string"},
					"limit": map[string]any{"type": "integer", "description": "default 30, max 100"},
					"repo":  repoProp,
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Path  string `json:"path"`
				Limit int    `json:"limit"`
				Repo  string `json:"repo"`
			}
			if len(args) > 0 {
				_ = json.Unmarshal(args, &a)
			}
			gh, ok := ghResolve(ghRepos, a.Repo)
			if !ok {
				return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, a.Repo))), nil
			}
			commits, err := gh.ListCommits(ctx, a.Path, a.Limit)
			if err != nil {
				return toolErr(err), nil
			}
			b, _ := json.Marshal(commits)
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})

	// gh_commit_get
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "gh_commit_get",
			Description: "Get a GitHub commit by sha (sha, repo?).",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"sha"},
				"properties": map[string]any{
					"sha":  map[string]any{"type": "string"},
					"repo": repoProp,
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				SHA  string `json:"sha"`
				Repo string `json:"repo"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.SHA == "" {
				return toolErr(fmt.Errorf("sha is required")), nil
			}
			gh, ok := ghResolve(ghRepos, a.Repo)
			if !ok {
				return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, a.Repo))), nil
			}
			c, err := gh.GetCommit(ctx, a.SHA)
			if err != nil {
				return toolErr(err), nil
			}
			b, _ := json.Marshal(c)
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})

	// gh_branch_list
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "gh_branch_list",
			Description: "List GitHub branches (repo?).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"repo": repoProp,
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Repo string `json:"repo"`
			}
			if len(args) > 0 {
				_ = json.Unmarshal(args, &a)
			}
			gh, ok := ghResolve(ghRepos, a.Repo)
			if !ok {
				return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, a.Repo))), nil
			}
			branches, err := gh.ListBranches(ctx)
			if err != nil {
				return toolErr(err), nil
			}
			b, _ := json.Marshal(branches)
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})

	// gh_branch_create
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "gh_branch_create",
			Description: "Create a GitHub branch (name, from?, repo?).",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"name"},
				"properties": map[string]any{
					"name": map[string]any{"type": "string"},
					"from": map[string]any{"type": "string", "description": "source branch (default: repo branch)"},
					"repo": repoProp,
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Name string `json:"name"`
				From string `json:"from"`
				Repo string `json:"repo"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Name == "" {
				return toolErr(fmt.Errorf("name is required")), nil
			}
			gh, ok := ghResolve(ghRepos, a.Repo)
			if !ok {
				return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, a.Repo))), nil
			}
			br, err := gh.CreateBranch(ctx, a.Name, a.From)
			if err != nil {
				return toolErr(err), nil
			}
			b, _ := json.Marshal(br)
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})

	// gh_file_delete
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "gh_file_delete",
			Description: "Delete a file from GitHub (path, message?, repo?).",
			Annotations: map[string]any{"destructiveHint": true},
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"path"},
				"properties": map[string]any{
					"path":    map[string]any{"type": "string"},
					"message": map[string]any{"type": "string"},
					"repo":    repoProp,
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Path    string `json:"path"`
				Message string `json:"message"`
				Repo    string `json:"repo"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Path == "" {
				return toolErr(fmt.Errorf("path is required")), nil
			}
			gh, ok := ghResolve(ghRepos, a.Repo)
			if !ok {
				return toolErr(fmt.Errorf("%s", ghErrMsg(ghRepos, a.Repo))), nil
			}
			if err := gh.DeleteFile(ctx, a.Path, a.Message); err != nil {
				return toolErr(err), nil
			}
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: "ok"}}}, nil
		},
	})
}
