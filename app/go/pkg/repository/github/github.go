package github

import (
	"context"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/x2v0/goshell/app/go/pkg/dns"
	"github.com/x2v0/goshell/app/go/pkg/repository"
)

// Repo — GitHub-репозиторий как источник (read-only через REST API).
// storageURL: github://owner/repo?branch=main (branch по умолчанию: main).
type Repo struct {
	owner  string
	repo   string
	branch string
	token  string
	base   string
	client *http.Client
	mu     sync.RWMutex
	last      time.Time
	treeMu    sync.Mutex
	treeCache *treeResp
	treeExp   time.Time
	treeETag  string
	rateMu     sync.Mutex
	rateRemain int
	rateReset  int64
	contentMu    sync.Mutex
	contentCache map[string]contentEntry
}

// ParseURL разбирает github://owner/repo?branch=main.
func ParseURL(raw string) (owner, repo, branch string, err error) {
	if !strings.HasPrefix(raw, "github://") {
		return "", "", "", fmt.Errorf("github: bad scheme: %q", raw)
	}
	u, err := url.Parse("https://" + strings.TrimPrefix(raw, "github://"))
	if err != nil {
		return "", "", "", err
	}
	parts := strings.SplitN(strings.Trim(u.Host+u.Path, "/"), "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", "", fmt.Errorf("github: need owner/repo: %q", raw)
	}
	branch = u.Query().Get("branch")
	return parts[0], parts[1], branch, nil
}

// githubAPIBase — base URL API; GITHUB_API_BASE для тестов (mock).
func githubAPIBase() string {
	if b := os.Getenv("GITHUB_API_BASE"); b != "" {
		return strings.TrimRight(b, "/")
	}
	return "https://api.github.com"
}

// New создаёт Repo. Токен — из env GITHUB_TOKEN (не query, API-02).
func New(storageURL string) (*Repo, error) {
	owner, repo, branch, err := ParseURL(storageURL)
	if err != nil {
		return nil, err
	}
	return &Repo{
		owner:  owner,
		repo:   repo,
		branch: branch,
		token:  os.Getenv("GITHUB_TOKEN"),
		base:   githubAPIBase(),
		client: &http.Client{
			Timeout:   30 * time.Second,
			Transport: githubTransport(),
		},
		last:   time.Now(),
	}, nil
}

func githubTransport() *http.Transport {
	if githubAPIBase() == "https://api.github.com" {
		return &http.Transport{DialContext: dns.NewDoH().DialContext}
	}
	return &http.Transport{}
}

func (r *Repo) do(ctx context.Context, method, path string) ([]byte, int, error) {
	return r.doBody(ctx, method, path, nil)
}

func (r *Repo) doBody(ctx context.Context, method, path string, body []byte) ([]byte, int, error) {
	_ = ctx
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, r.base+path, rdr)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "goshell")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if r.token != "" {
		req.Header.Set("Authorization", "Bearer "+r.token)
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	r.recordRate(resp)
	b, _ := io.ReadAll(resp.Body)
	return b, resp.StatusCode, nil
}

func (r *Repo) doETag(ctx context.Context, method, path, etag string) ([]byte, int, string, error) {
	_ = ctx
	req, err := http.NewRequestWithContext(context.Background(), method, r.base+path, nil)
	if err != nil {
		return nil, 0, "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "goshell")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	if r.token != "" {
		req.Header.Set("Authorization", "Bearer "+r.token)
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, 0, "", err
	}
	defer resp.Body.Close()
	r.recordRate(resp)
	ne := resp.Header.Get("ETag")
	b, _ := io.ReadAll(resp.Body)
	return b, resp.StatusCode, ne, nil
}

type treeResp struct {
	Tree []struct {
		Path string `json:"path"`
		Type string `json:"type"`
		Size int64  `json:"size"`
	} `json:"tree"`
	Message string `json:"message"`
}

func (r *Repo) ensureBranch(ctx context.Context) error {
	r.mu.RLock()
	b := r.branch
	r.mu.RUnlock()
	if b != "" {
		return nil
	}
	body, code, err := r.do(ctx, "GET", fmt.Sprintf("/repos/%s/%s", r.owner, r.repo))
	if err != nil {
		return err
	}
	if code != 200 {
		return fmt.Errorf("github: repo %s/%s: %d %s", r.owner, r.repo, code, strings.TrimSpace(string(body)))
	}
	var info struct {
		DefaultBranch string `json:"default_branch"`
	}
	if err := json.Unmarshal(body, &info); err != nil {
		return err
	}
	if info.DefaultBranch == "" {
		info.DefaultBranch = "main"
	}
	r.mu.Lock()
	r.branch = info.DefaultBranch
	r.mu.Unlock()
	return nil
}

const ttlTree = 60 * time.Second

func (r *Repo) tree(ctx context.Context) (*treeResp, error) {
	r.treeMu.Lock()
	if r.treeCache != nil && time.Now().Before(r.treeExp) {
		tr := r.treeCache
		r.treeMu.Unlock()
		return tr, nil
	}
	r.treeMu.Unlock()
	if err := r.ensureBranch(ctx); err != nil {
		return nil, err
	}
	r.treeMu.Lock()
	etag := r.treeETag
	cached := r.treeCache
	r.treeMu.Unlock()
	body, code, ne, err := r.doETag(ctx, "GET", fmt.Sprintf("/repos/%s/%s/git/trees/%s?recursive=1", r.owner, r.repo, r.branch), etag)
	if err != nil {
		return nil, err
	}
	if code == 304 && cached != nil {
		r.treeMu.Lock()
		r.treeExp = time.Now().Add(ttlTree)
		if ne != "" {
			r.treeETag = ne
		}
		r.treeMu.Unlock()
		return cached, nil
	}
	if code == 404 {
		return nil, repository.ErrNotFound
	}
	if code != 200 {
		return nil, fmt.Errorf("github: tree %s: %d %s", r.branch, code, strings.TrimSpace(string(body)))
	}
	var tr treeResp
	if err := json.Unmarshal(body, &tr); err != nil {
		return nil, err
	}
	if tr.Message != "" {
		return nil, fmt.Errorf("github: %s", tr.Message)
	}
	r.treeMu.Lock()
	r.treeCache = &tr
	r.treeExp = time.Now().Add(ttlTree)
	if ne != "" {
		r.treeETag = ne
	}
	r.treeMu.Unlock()
	return &tr, nil
}

func (r *Repo) List(ctx context.Context, dir string) ([]repository.Entry, error) {
	tr, err := r.tree(ctx)
	if err != nil {
		return nil, err
	}
	prefix := strings.Trim(dir, "/")
	if prefix != "" {
		prefix += "/"
	}
	seen := map[string]bool{}
	out := make([]repository.Entry, 0)
	for _, t := range tr.Tree {
		p := t.Path
		if prefix != "" && !strings.HasPrefix(p, prefix) {
			continue
		}
		rest := strings.TrimPrefix(p, prefix)
		if rest == "" || strings.Contains(rest, "/") {
			continue
		}
		if seen[rest] {
			continue
		}
		seen[rest] = true
		out = append(out, repository.Entry{
			Path:    prefix + rest,
			IsDir:   t.Type == "tree",
			Size:    t.Size,
			ModTime: r.LastModified(),
		})
	}
	return out, nil
}

type contentEntry struct {
	etag string
	data []byte
	exp  time.Time
}

const ttlContent = 30 * time.Second

func (r *Repo) recordRate(resp *http.Response) {
	rem := resp.Header.Get("X-RateLimit-Remaining")
	rst := resp.Header.Get("X-RateLimit-Reset")
	if rem == "" && rst == "" {
		return
	}
	r.rateMu.Lock()
	if rem != "" {
		var n int
		if _, err := fmt.Sscanf(rem, "%d", &n); err == nil {
			r.rateRemain = n
		}
	}
	if rst != "" {
		var v int64
		if _, err := fmt.Sscanf(rst, "%d", &v); err == nil {
			r.rateReset = v
		}
	}
	r.rateMu.Unlock()
}

func (r *Repo) RateLimit() (remaining int, reset time.Time) {
	r.rateMu.Lock()
	defer r.rateMu.Unlock()
	if r.rateReset > 0 {
		reset = time.Unix(r.rateReset, 0)
	}
	return r.rateRemain, reset
}

type contentResp struct {
	Content  string `json:"content"`
	Encoding string `json:"encoding"`
	Message  string `json:"message"`
	Sha      string `json:"sha"`
}

func (r *Repo) Get(ctx context.Context, path string) ([]byte, error) {
	p := strings.TrimPrefix(path, "/")
	if p == "" {
		return nil, repository.ErrNotFound
	}
	r.contentMu.Lock()
	var etag string
	var cachedData []byte
	if r.contentCache != nil {
		if e, ok := r.contentCache[p]; ok {
			if time.Now().Before(e.exp) {
				data := append([]byte(nil), e.data...)
				r.contentMu.Unlock()
				return data, nil
			}
			etag = e.etag
			cachedData = append([]byte(nil), e.data...)
		}
	}
	r.contentMu.Unlock()
	if err := r.ensureBranch(ctx); err != nil {
		return nil, err
	}
	body, code, ne, err := r.doETag(ctx, "GET", fmt.Sprintf("/repos/%s/%s/contents/%s?ref=%s", r.owner, r.repo, p, r.branch), etag)
	if err != nil {
		return nil, err
	}
	if code == 304 && cachedData != nil {
		r.contentMu.Lock()
		if r.contentCache == nil {
			r.contentCache = map[string]contentEntry{}
		}
		r.contentCache[p] = contentEntry{etag: ne, data: cachedData, exp: time.Now().Add(ttlContent)}
		r.contentMu.Unlock()
		return cachedData, nil
	}
	if code == 404 {
		return nil, repository.ErrNotFound
	}
	if code != 200 {
		return nil, fmt.Errorf("github: get %s: %d %s", p, code, strings.TrimSpace(string(body)))
	}
	var cr contentResp
	if err := json.Unmarshal(body, &cr); err != nil {
		return nil, err
	}
	if cr.Message != "" {
		return nil, fmt.Errorf("github: %s", cr.Message)
	}
	var data []byte
	if cr.Encoding == "base64" {
		d, derr := base64.StdEncoding.DecodeString(strings.ReplaceAll(cr.Content, "\n", ""))
		if derr != nil {
			return nil, derr
		}
		data = d
	} else {
		data = []byte(cr.Content)
	}
	r.contentMu.Lock()
	if r.contentCache == nil {
		r.contentCache = map[string]contentEntry{}
	}
	r.contentCache[p] = contentEntry{etag: ne, data: append([]byte(nil), data...), exp: time.Now().Add(ttlContent)}
	r.contentMu.Unlock()
	return data, nil
}

func (r *Repo) Save(ctx context.Context, path string, data []byte) error {
	if r.token == "" {
		return repository.ErrReadOnly
	}
	if err := r.ensureBranch(ctx); err != nil {
		return err
	}
	p := strings.TrimPrefix(path, "/")
	if p == "" {
		return fmt.Errorf("github: empty path")
	}
	var sha string
	body, code, err := r.do(ctx, "GET", fmt.Sprintf("/repos/%s/%s/contents/%s?ref=%s", r.owner, r.repo, p, r.branch))
	if err != nil {
		return err
	}
	if code == 200 {
		var cr contentResp
		if err := json.Unmarshal(body, &cr); err == nil {
			sha = cr.Sha
		}
	} else if code != 404 {
		return fmt.Errorf("github: save get %s: %d %s", p, code, strings.TrimSpace(string(body)))
	}
	payload := map[string]any{
		"message": "goshell: update " + p,
		"content": base64.StdEncoding.EncodeToString(data),
		"branch":  r.branch,
	}
	if sha != "" {
		payload["sha"] = sha
	}
	pb, _ := json.Marshal(payload)
	body, code, err = r.doBody(ctx, "PUT", fmt.Sprintf("/repos/%s/%s/contents/%s", r.owner, r.repo, p), pb)
	if err != nil {
		return err
	}
	if code == 409 {
		return repository.ErrUnknownResult
	}
	if code != 200 && code != 201 {
		return fmt.Errorf("github: put %s: %d %s", p, code, strings.TrimSpace(string(body)))
	}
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

func (r *Repo) Refresh() repository.RefreshResult {
	r.treeMu.Lock()
	r.treeCache = nil
	r.treeExp = time.Time{}
	r.treeMu.Unlock()
	r.mu.Lock()
	r.last = time.Now()
	r.mu.Unlock()
	return repository.RefreshResult{Success: true}
}

func (r *Repo) LastModified() time.Time {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.last
}

func (r *Repo) Close() error { return nil }

var _ repository.Repository = (*Repo)(nil)
