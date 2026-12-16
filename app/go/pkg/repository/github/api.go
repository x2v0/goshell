package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"github.com/x2v0/goshell/app/go/pkg/repository"
	"strings"
)

// Issue — GitHub issue (REST /repos/{owner}/{repo}/issues).
type Issue struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state"`
	Body   string `json:"body"`
	URL    string `json:"html_url"`
}

// Pull — GitHub pull request.
type Pull struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state"`
	Head   string `json:"-"`
	Base   string `json:"-"`
	URL    string `json:"html_url"`
}

// SearchResult — /search/code или /search/repositories.
type SearchResult struct {
	TotalCount int    `json:"total_count"`
	Items      []Item `json:"items"`
}

type Item struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	FullName string `json:"full_name"`
	URL      string `json:"html_url"`
}

func (r *Repo) ListIssues(ctx context.Context, state string) ([]Issue, error) {
	if state == "" {
		state = "open"
	}
	body, code, err := r.do(ctx, "GET", fmt.Sprintf("/repos/%s/%s/issues?state=%s&per_page=30", r.owner, r.repo, url.QueryEscape(state)))
	if err != nil {
		return nil, err
	}
	if code != 200 {
		return nil, fmt.Errorf("github: issues: %d %s", code, strings.TrimSpace(string(body)))
	}
	var out []Issue
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Repo) CreateIssue(ctx context.Context, title, body string, labels []string) (*Issue, error) {
	if r.token == "" {
		return nil, fmt.Errorf("github: token required (GITHUB_TOKEN)")
	}
	payload := map[string]any{"title": title, "body": body}
	if len(labels) > 0 {
		payload["labels"] = labels
	}
	pb, _ := json.Marshal(payload)
	resp, code, err := r.doBody(ctx, "POST", fmt.Sprintf("/repos/%s/%s/issues", r.owner, r.repo), pb)
	if err != nil {
		return nil, err
	}
	if code != 201 {
		return nil, fmt.Errorf("github: create issue: %d %s", code, strings.TrimSpace(string(resp)))
	}
	var is Issue
	if err := json.Unmarshal(resp, &is); err != nil {
		return nil, err
	}
	return &is, nil
}

func (r *Repo) ListPRs(ctx context.Context, state string) ([]Pull, error) {
	if state == "" {
		state = "open"
	}
	body, code, err := r.do(ctx, "GET", fmt.Sprintf("/repos/%s/%s/pulls?state=%s&per_page=30", r.owner, r.repo, url.QueryEscape(state)))
	if err != nil {
		return nil, err
	}
	if code != 200 {
		return nil, fmt.Errorf("github: pulls: %d %s", code, strings.TrimSpace(string(body)))
	}
	var out []Pull
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Repo) CreatePR(ctx context.Context, title, head, base, body string) (*Pull, error) {
	if r.token == "" {
		return nil, fmt.Errorf("github: token required (GITHUB_TOKEN)")
	}
	if base == "" {
		base = r.branch
	}
	pb, _ := json.Marshal(map[string]any{"title": title, "head": head, "base": base, "body": body})
	resp, code, err := r.doBody(ctx, "POST", fmt.Sprintf("/repos/%s/%s/pulls", r.owner, r.repo), pb)
	if err != nil {
		return nil, err
	}
	if code != 201 {
		return nil, fmt.Errorf("github: create pr: %d %s", code, strings.TrimSpace(string(resp)))
	}
	var p Pull
	if err := json.Unmarshal(resp, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repo) SearchCode(ctx context.Context, query string) (*SearchResult, error) {
	q := url.QueryEscape(query + " repo:" + r.owner + "/" + r.repo)
	body, code, err := r.do(ctx, "GET", "/search/code?q="+q)
	if err != nil {
		return nil, err
	}
	if code != 200 {
		return nil, fmt.Errorf("github: search code: %d %s", code, strings.TrimSpace(string(body)))
	}
	var sr SearchResult
	if err := json.Unmarshal(body, &sr); err != nil {
		return nil, err
	}
	return &sr, nil
}

// GraphQL — универсальный GraphQL (Projects v2, всё, что не отдаёт REST).
func (r *Repo) GraphQL(ctx context.Context, query string, variables map[string]any) (json.RawMessage, error) {
	if r.token == "" {
		return nil, fmt.Errorf("github: token required (GITHUB_TOKEN)")
	}
	payload := map[string]any{"query": query, "variables": variables}
	pb, _ := json.Marshal(payload)
	resp, code, err := r.doBody(ctx, "POST", "/graphql", pb)
	if err != nil {
		return nil, err
	}
	if code != 200 {
		return nil, fmt.Errorf("github: graphql: %d %s", code, strings.TrimSpace(string(resp)))
	}
	var out struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(resp, &out); err != nil {
		return nil, err
	}
	if len(out.Errors) > 0 {
		return nil, fmt.Errorf("github: graphql: %s", out.Errors[0].Message)
	}
	return out.Data, nil
}

// Raw — универсальный вызов REST (как gh api): method + path + optional body.
func (r *Repo) Raw(ctx context.Context, method, path string, body []byte) ([]byte, int, error) {
	return r.doBody(ctx, method, path, body)
}

// Release — GitHub release (REST /repos/{owner}/{repo}/releases).
type Release struct {
	ID      int    `json:"id"`
	TagName string `json:"tag_name"`
	Name    string `json:"name"`
	Body    string `json:"body"`
	Draft   bool   `json:"draft"`
	URL     string `json:"html_url"`
}

// Commit — GitHub commit (REST /repos/{owner}/{repo}/commits).
type Commit struct {
	SHA     string `json:"sha"`
	Message string `json:"-"`
	URL     string `json:"html_url"`
	Author  struct {
		Login string `json:"login"`
	} `json:"author"`
	Commit struct {
		Message string `json:"message"`
		Author  struct {
			Name string `json:"name"`
			Date string `json:"date"`
		} `json:"author"`
	} `json:"commit"`
}

// Branch — GitHub branch (REST /repos/{owner}/{repo}/branches).
type Branch struct {
	Name   string `json:"name"`
	Commit struct {
		SHA string `json:"sha"`
	} `json:"commit"`
	Protected bool `json:"protected"`
}

func (r *Repo) ListReleases(ctx context.Context) ([]Release, error) {
	body, code, err := r.do(ctx, "GET", fmt.Sprintf("/repos/%s/%s/releases?per_page=30", r.owner, r.repo))
	if err != nil {
		return nil, err
	}
	if code != 200 {
		return nil, fmt.Errorf("github: releases: %d %s", code, strings.TrimSpace(string(body)))
	}
	var out []Release
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Repo) GetRelease(ctx context.Context, id int) (*Release, error) {
	body, code, err := r.do(ctx, "GET", fmt.Sprintf("/repos/%s/%s/releases/%d", r.owner, r.repo, id))
	if err != nil {
		return nil, err
	}
	if code == 404 {
		return nil, repository.ErrNotFound
	}
	if code != 200 {
		return nil, fmt.Errorf("github: release %d: %d %s", id, code, strings.TrimSpace(string(body)))
	}
	var rel Release
	if err := json.Unmarshal(body, &rel); err != nil {
		return nil, err
	}
	return &rel, nil
}

func (r *Repo) CreateRelease(ctx context.Context, tag, name, body string) (*Release, error) {
	if r.token == "" {
		return nil, fmt.Errorf("github: token required (GITHUB_TOKEN)")
	}
	payload := map[string]any{"tag_name": tag, "name": name, "body": body}
	pb, _ := json.Marshal(payload)
	resp, code, err := r.doBody(ctx, "POST", fmt.Sprintf("/repos/%s/%s/releases", r.owner, r.repo), pb)
	if err != nil {
		return nil, err
	}
	if code != 201 {
		return nil, fmt.Errorf("github: create release: %d %s", code, strings.TrimSpace(string(resp)))
	}
	var rel Release
	if err := json.Unmarshal(resp, &rel); err != nil {
		return nil, err
	}
	return &rel, nil
}

func (r *Repo) ListCommits(ctx context.Context, path string, limit int) ([]Commit, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	u := fmt.Sprintf("/repos/%s/%s/commits?per_page=%d", r.owner, r.repo, limit)
	if path != "" {
		u += "&path=" + url.QueryEscape(path)
	}
	body, code, err := r.do(ctx, "GET", u)
	if err != nil {
		return nil, err
	}
	if code != 200 {
		return nil, fmt.Errorf("github: commits: %d %s", code, strings.TrimSpace(string(body)))
	}
	var out []Commit
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Repo) GetCommit(ctx context.Context, sha string) (*Commit, error) {
	body, code, err := r.do(ctx, "GET", fmt.Sprintf("/repos/%s/%s/commits/%s", r.owner, r.repo, sha))
	if err != nil {
		return nil, err
	}
	if code == 404 {
		return nil, repository.ErrNotFound
	}
	if code != 200 {
		return nil, fmt.Errorf("github: commit %s: %d %s", sha, code, strings.TrimSpace(string(body)))
	}
	var c Commit
	if err := json.Unmarshal(body, &c); err != nil {
		return nil, err
	}
	c.Message = c.Commit.Message
	return &c, nil
}

func (r *Repo) ListBranches(ctx context.Context) ([]Branch, error) {
	body, code, err := r.do(ctx, "GET", fmt.Sprintf("/repos/%s/%s/branches?per_page=100", r.owner, r.repo))
	if err != nil {
		return nil, err
	}
	if code != 200 {
		return nil, fmt.Errorf("github: branches: %d %s", code, strings.TrimSpace(string(body)))
	}
	var out []Branch
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Repo) CreateBranch(ctx context.Context, name, from string) (*Branch, error) {
	if r.token == "" {
		return nil, fmt.Errorf("github: token required (GITHUB_TOKEN)")
	}
	if name == "" {
		return nil, fmt.Errorf("github: branch name required")
	}
	if from == "" {
		from = r.branch
	}
	// 1. sha of from
	body, code, err := r.do(ctx, "GET", fmt.Sprintf("/repos/%s/%s/git/ref/heads/%s", r.owner, r.repo, from))
	if err != nil {
		return nil, err
	}
	if code == 404 {
		return nil, fmt.Errorf("github: ref not found: %s", from)
	}
	if code != 200 {
		return nil, fmt.Errorf("github: ref %s: %d %s", from, code, strings.TrimSpace(string(body)))
	}
	var ref struct {
		Object struct {
			SHA string `json:"sha"`
		} `json:"object"`
	}
	if err := json.Unmarshal(body, &ref); err != nil {
		return nil, err
	}
	if ref.Object.SHA == "" {
		return nil, fmt.Errorf("github: empty sha for ref %s", from)
	}
	// 2. POST /git/refs
	payload := map[string]any{"ref": "refs/heads/" + name, "sha": ref.Object.SHA}
	pb, _ := json.Marshal(payload)
	resp, code, err := r.doBody(ctx, "POST", fmt.Sprintf("/repos/%s/%s/git/refs", r.owner, r.repo), pb)
	if err != nil {
		return nil, err
	}
	if code != 201 {
		return nil, fmt.Errorf("github: create branch %s: %d %s", name, code, strings.TrimSpace(string(resp)))
	}
	return &Branch{Name: name, Commit: struct {
		SHA string `json:"sha"`
	}{SHA: ref.Object.SHA}}, nil
}

func (r *Repo) DeleteFile(ctx context.Context, path, message string) error {
	if r.token == "" {
		return repository.ErrReadOnly
	}
	p := strings.TrimPrefix(path, "/")
	if p == "" {
		return fmt.Errorf("github: empty path")
	}
	// 1. sha
	body, code, err := r.do(ctx, "GET", fmt.Sprintf("/repos/%s/%s/contents/%s?ref=%s", r.owner, r.repo, p, r.branch))
	if err != nil {
		return err
	}
	if code == 404 {
		return repository.ErrNotFound
	}
	if code != 200 {
		return fmt.Errorf("github: delete get %s: %d %s", p, code, strings.TrimSpace(string(body)))
	}
	var cr contentResp
	if err := json.Unmarshal(body, &cr); err != nil {
		return err
	}
	if cr.Sha == "" {
		return fmt.Errorf("github: delete %s: empty sha", p)
	}
	if message == "" {
		message = "goshell: delete " + p
	}
	payload := map[string]any{
		"message": message,
		"sha":     cr.Sha,
		"branch":  r.branch,
	}
	pb, _ := json.Marshal(payload)
	body, code, err = r.doBody(ctx, "DELETE", fmt.Sprintf("/repos/%s/%s/contents/%s", r.owner, r.repo, p), pb)
	if err != nil {
		return err
	}
	if code != 200 && code != 204 {
		return fmt.Errorf("github: delete %s: %d %s", p, code, strings.TrimSpace(string(body)))
	}
	// инвалидация кэша (как Save)
	r.treeMu.Lock()
	r.treeCache = nil
	r.treeExp = time.Time{}
	r.treeMu.Unlock()
	r.contentMu.Lock()
	r.contentCache = nil
	r.contentMu.Unlock()
	r.mu.Lock()
	r.last = time.Now()
	r.mu.Unlock()
	return nil
}
