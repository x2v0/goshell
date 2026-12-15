package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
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
