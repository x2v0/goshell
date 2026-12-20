// Command server-min is the minimal goshell server (clean goRO).
//
// Minimal functionality:
//   - GET /api/hello   — health/liveness
//   - GET /api/info    — app/version/mode
//   - GET /api/options — server options (root, mode, variant, version, endpoints)
//   - GET /api/files?dir=... — read-only directory listing under -root
//
// No MCP, no GitHub, no Android API, no WebView-dbg, no events/ws.
// This is the template for external APKs (e.g. nsvca-go) — take it as a base.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type infoResponse struct {
	App     string `json:"app"`
	Version string `json:"version"`
	Mode    string `json:"mode"`
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func main() {
	addr := flag.String("addr", "127.0.0.1:7788", "listen address")
	root := flag.String("root", ".", "root dir for /api/files")
	flag.Parse()

	mux := http.NewServeMux()

	mux.HandleFunc("/api/hello", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"hello": "goshell-min"})
	})

	mux.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, infoResponse{App: "goshell", Version: "0.1.8", Mode: "goRO-min"})
	})

	mux.HandleFunc("/api/options", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{
			"root":      *root,
			"mode":      "ro",
			"variant":   "goRO-min",
			"version":   "0.1.8",
			"endpoints": []string{"/api/hello", "/api/info", "/api/options", "/api/files"},
		})
	})

	mux.HandleFunc("/api/files", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		dir := r.URL.Query().Get("dir")
		clean := filepath.Clean(filepath.Join(*root, dir))
		rel, err := filepath.Rel(*root, clean)
		if err != nil || strings.HasPrefix(rel, "..") {
			http.Error(w, "bad dir", http.StatusBadRequest)
			return
		}
		entries, err := os.ReadDir(clean)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		out := make([]map[string]any, 0, len(entries))
		for _, e := range entries {
			out = append(out, map[string]any{"name": e.Name(), "isDir": e.IsDir()})
		}
		writeJSON(w, out)
	})

	log.Printf("goshell-min: listening on %s (root=%s)", *addr, *root)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatal(err)
	}
}
