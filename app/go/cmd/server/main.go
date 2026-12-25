package main

import (
	"crypto/subtle"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"sync"

	"github.com/x2v0/goshell/app/go/pkg/repository"
	"github.com/x2v0/goshell/app/go/pkg/repository/github"
	"github.com/x2v0/goshell/app/go/pkg/android-api"

	webviewdbg "github.com/x2v0/webview-dbg"
)

var logMu sync.Mutex
var logBuf []string
var logMax = 500

const version = "0.1.8"

// initShellRestFn — hook for /shell REST (set in shell_rest.go under //go:build rw).
// nil in RO → /shell not registered.
var initShellRestFn func(*shellCfg) http.HandlerFunc

// initMeshFn — hook for mesh (set in mesh_sick.go under //go:build sick).
// nil in RO/non-sick → mesh not started.
var initMeshFn func()

type ringWriter struct{}

func (ringWriter) Write(p []byte) (int, error) {
	logMu.Lock()
	defer logMu.Unlock()
	logBuf = append(logBuf, strings.TrimRight(string(p), "\n"))
	if len(logBuf) > logMax {
		logBuf = logBuf[len(logBuf)-logMax:]
	}
	return len(p), nil
}

func setupMux(repo repository.Repository, root string, token string, bus *Bus, ghRepos map[string]*github.Repo, opts Options, api *androidapi.API, dev bool, uiDir string, shCfg *shellCfg) *http.ServeMux {
	mux := http.NewServeMux()

	auth := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if token == "" {
				h(w, r)
				return
			}
			t := r.Header.Get("Authorization")
			if len(t) >= 7 && strings.EqualFold(t[:7], "Bearer ") {
				t = t[7:]
			}
			if subtle.ConstantTimeCompare([]byte(t), []byte(token)) != 1 {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			h(w, r)
		}
	}

	mux.HandleFunc("/api/logs", auth(func(w http.ResponseWriter, r *http.Request) {
		logMu.Lock()
		buf := strings.Join(logBuf, "\n")
		logMu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"logs": buf})
	}))

	mux.HandleFunc("/api/files", auth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			var body struct {
				Path      string `json:"path"`
				Content   string `json:"content"`
				RequestID string `json:"requestId"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if body.RequestID == "" {
				http.Error(w, "requestId is required (SRS Write intent)", http.StatusBadRequest)
				return
			}
			if prev, ok := idemGet(body.RequestID); ok {
				w.WriteHeader(prev.status)
				w.Write([]byte(prev.body))
				return
			}
			err := repo.Save(r.Context(), body.Path, []byte(body.Content))
			if err != nil {
				if errors.Is(err, repository.ErrReadOnly) {
					idemPut(body.RequestID, idemResult{http.StatusMethodNotAllowed, "read-only repository\n"})
					http.Error(w, "read-only repository", http.StatusMethodNotAllowed)
					return
				}
				if errors.Is(err, repository.ErrUnknownResult) {
					http.Error(w, "unknown result — retry with the same requestId", http.StatusServiceUnavailable)
					return
				}
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			bus.Emit("file", map[string]any{"path": body.Path})
			idemPut(body.RequestID, idemResult{http.StatusOK, ""})
			w.WriteHeader(http.StatusOK)
			return
		case http.MethodGet:
		if path := r.URL.Query().Get("path"); path != "" {
			data, err := repo.Get(r.Context(), path)
			if err != nil {
				if errors.Is(err, repository.ErrNotFound) {
					http.NotFound(w, r)
					return
				}
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/octet-stream")
			w.WriteHeader(http.StatusOK)
			w.Write(data)
			return
		}
		dir := r.URL.Query().Get("dir")
		entries, err := repo.List(r.Context(), dir)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(entries)
		default:
			w.Header().Set("Allow", "GET, POST")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	mux.HandleFunc("/api/options", auth(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(opts)
	}))

	mux.HandleFunc("/andr/", auth(func(w http.ResponseWriter, r *http.Request) {
		method := strings.TrimPrefix(r.URL.Path, "/andr/")
		if method == "" {
			http.NotFound(w, r)
			return
		}
		params := map[string]any{}
		for k, v := range r.URL.Query() {
			if len(v) > 0 {
				params[k] = v[0]
			}
		}
		data, err := api.Call(r.Context(), method, params)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	}))
	mux.HandleFunc("/api/events", auth(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		topics := strings.Split(r.URL.Query().Get("topic"), ",")
		if len(topics) == 1 && topics[0] == "" {
			topics = []string{"*"}
		}
		var lastID int64
		if s := r.URL.Query().Get("lastId"); s != "" {
			v, err := strconv.ParseInt(s, 10, 64)
			if err != nil {
				http.Error(w, "lastId must be int64", http.StatusBadRequest)
				return
			}
			lastID = v
		}
		if ws := r.URL.Query().Get("wait"); ws != "" {
			sec, err := strconv.ParseFloat(ws, 64)
			if err != nil || sec <= 0 {
				http.Error(w, "wait must be positive number (seconds)", http.StatusBadRequest)
				return
			}
			d := time.Duration(sec * float64(time.Second))
			if d > 25*time.Second {
				d = 25 * time.Second
			}
			ch, unsub := bus.Subscribe(topics, lastID)
			defer unsub()
			var got []Event
			timer := time.NewTimer(d)
			defer timer.Stop()
		loop:
			for {
				select {
				case <-r.Context().Done():
					return
				case <-timer.C:
					break loop
				case e := <-ch:
					got = append(got, e)
					break loop
				}
			}
			if len(got) == 0 {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(got)
			return
		}
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}
		ch, unsub := bus.Subscribe(topics, lastID)
		defer unsub()
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")
		flusher.Flush()
		for {
			select {
			case <-r.Context().Done():
				return
			case e := <-ch:
				b, _ := json.Marshal(e)
				fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", e.ID, e.Topic, b)
				flusher.Flush()
			}
		}
	}))

	mux.HandleFunc("/api/ws", auth(wsHandler(bus)))

	mux.HandleFunc("/api/devtools/json", auth(webviewdbg.Handler(os.Getpid)))

	mux.HandleFunc("/api/", auth(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))

	mux.HandleFunc("/mcp", auth(mcpHandler(repo, bus, ghRepos, opts, api)))

	if initShellRestFn != nil {
		mux.HandleFunc("/shell", auth(initShellRestFn(shCfg)))
	}

	setupUI(mux, token, dev, uiDir)

	return mux
}

func setupGitHubRepos(list string) (map[string]*github.Repo, error) {
	out := map[string]*github.Repo{}
	for _, spec := range strings.Split(list, ",") {
		spec = strings.TrimSpace(spec)
		if spec == "" {
			continue
		}
		repo, err := github.New("github://" + spec)
		if err != nil {
			return nil, err
		}
		out[spec] = repo
	}
	return out, nil
}

func main() {
	root := flag.String("root", "content", "content directory")
	port := flag.Int("port", 8333, "HTTP listen port")
	token := flag.String("token", "", "API token")
	storageURL := flag.String("storage-url", "", "storage URL (safblob://app/<tree>, file:///path)")
	_ = flag.String("log-level", "info", "ignored")
	ghList := flag.String("gh", "", "github repos (owner/repo, comma-separated)")
	allowShell := flag.Bool("allow-shell", false, "enable shell_exec MCP tool")
	shellAllow := flag.String("shell-allow", "", "extra allowed commands (comma-separated)")
	shellTimeout := flag.Duration("shell-timeout", 30*time.Second, "shell_exec default timeout")
	shellMaxOut := flag.Int("shell-max-output", 262144, "shell_exec max stdout/stderr bytes")
	devFlag := flag.Bool("dev", false, "dev mode: serve UI from disk (hot reload)")
	uiDir := flag.String("ui-dir", "app/go/cmd/server/ui", "UI dir for -dev mode")
	pollEvents := flag.Bool("poll-events", false, "poll Android events (battery/network/theme/screen-lock/low-memory)")
	pollInterval := flag.Duration("poll-interval", 30*time.Second, "android events polling interval")
	flag.Parse()
	if *token == "" {
		log.Fatal("token is required (SRS API-03)")
	}
	if *allowShell && mode != "rw" {
		log.Fatal("shell requires rw build (use goRW/webRW; SRS SHELL-01)")
	}

	log.SetOutput(io.MultiWriter(os.Stdout, ringWriter{}))

	repo, err := setupStorage(*root, *storageURL)
	if err != nil {
		log.Fatalf("Storage init failed: %v", err)
	}

	ghRepos, err := setupGitHubRepos(*ghList)
	if err != nil {
		log.Fatalf("GitHub init failed: %v", err)
	}
	shCfg := newShellCfg(*allowShell, *shellAllow, *shellTimeout, *shellMaxOut, *root)
	if initMCPShellFn != nil {
		initMCPShellFn(shCfg)
	}
	if initMeshFn != nil {
		initMeshFn()
	}
	if initMCPMeshFn != nil {
		initMCPMeshFn()
	}
	opts := buildOptions(*root, *storageURL, ghRepos, shCfg)
	api := androidapi.New()
	api.Start(context.Background())
	bus := NewBus(100)
	if *pollEvents {
		go startAndroidEvents(context.Background(), api, bus, *pollInterval)
	}
	mux := setupMux(repo, *root, *token, bus, ghRepos, opts, api, *devFlag, *uiDir, shCfg)
	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
