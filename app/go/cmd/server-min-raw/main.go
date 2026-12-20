// Command server-min-raw is the minimal goshell server (clean goRO, no net/http).
//
// Minimal functionality (GET only):
//   - /api/hello   — health/liveness
//   - /api/info    — app/version/mode
//   - /api/options — server options (root, mode, variant, version, endpoints)
//   - /api/files?dir=... — read-only directory listing under -root
//
// No net/http, no TLS, no HTTP/2, no x509. Only net + bufio + encoding/json.
// This is the template for external APKs (e.g. nsvca-go) — take it as a base.
package main

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
)

type infoResponse struct {
	App     string `json:"app"`
	Version string `json:"version"`
	Mode    string `json:"mode"`
}

//go:embed ui/index.html
var indexHTML []byte

//go:embed ui/app.js
var appJS []byte

//go:embed ui/style.css
var styleCSS []byte

type uiFile struct {
	data []byte
	ct   string
}

func uiFileByName(name string) (uiFile, bool) {
	switch name {
	case "index.html":
		return uiFile{indexHTML, "text/html; charset=utf-8"}, true
	case "app.js":
		return uiFile{appJS, "application/javascript; charset=utf-8"}, true
	case "style.css":
		return uiFile{styleCSS, "text/css; charset=utf-8"}, true
	}
	return uiFile{}, false
}

func main() {
	addr := flag.String("addr", "127.0.0.1:7788", "listen address")
	root := flag.String("root", ".", "root dir for /api/files")
	flag.Parse()

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	log.Printf("goshell-min-raw: listening on %s (root=%s)", *addr, *root)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept: %v", err)
			continue
		}
		go handleConn(conn, *root)
	}
}

func handleConn(conn net.Conn, root string) {
	defer conn.Close()
	r := bufio.NewReader(conn)

	// request line: "GET /api/hello HTTP/1.1"
	line, err := r.ReadString('\n')
	if err != nil {
		return
	}
	parts := strings.Fields(strings.TrimSpace(line))
	if len(parts) < 2 {
		writeHTTP(conn, 400, "Bad Request", []byte(`{"error":"bad request"}`))
		return
	}
	method, target := parts[0], parts[1]

	// read headers until blank line (we ignore them)
	for {
		h, err := r.ReadString('\n')
		if err != nil || h == "\r\n" || h == "\n" {
			break
		}
	}

	if method != "GET" {
		writeHTTP(conn, 405, "Method Not Allowed", []byte(`{"error":"method not allowed"}`))
		return
	}

	path := target
	query := ""
	if i := strings.IndexByte(target, '?'); i >= 0 {
		path = target[:i]
		query = target[i+1:]
	}

	switch path {
	case "/":
		f, ok := uiFileByName("index.html")
		if !ok {
			writeHTTP(conn, 404, "Not Found", []byte(`{"error":"not found"}`))
			return
		}
		writeHTTP(conn, 200, "OK", f.data, f.ct)
	case "/ui/app.js", "/ui/style.css", "/ui/index.html":
		name := strings.TrimPrefix(path, "/ui/")
		f, ok := uiFileByName(name)
		if !ok {
			writeHTTP(conn, 404, "Not Found", []byte(`{"error":"not found"}`))
			return
		}
		writeHTTP(conn, 200, "OK", f.data, f.ct)
	case "/api/hello":
		writeJSON(conn, map[string]string{"hello": "goshell-min"})
	case "/api/info":
		writeJSON(conn, infoResponse{App: "goshell", Version: "0.1.8", Mode: "goRO-min"})
	case "/api/options":
		writeJSON(conn, map[string]any{
			"root":      root,
			"mode":      "ro",
			"variant":   "goRO-min",
			"version":   "0.1.8",
			"endpoints": []string{"/api/hello", "/api/info", "/api/options", "/api/files"},
		})
	case "/api/files":
		dir := parseQueryDir(query)
		clean := filepath.Clean(filepath.Join(root, dir))
		rel, err := filepath.Rel(root, clean)
		if err != nil || strings.HasPrefix(rel, "..") {
			writeHTTP(conn, 400, "Bad Request", []byte(`{"error":"bad dir"}`))
			return
		}
		entries, err := os.ReadDir(clean)
		if err != nil {
			writeHTTP(conn, 404, "Not Found", []byte(`{"error":"not found"}`))
			return
		}
		out := make([]map[string]any, 0, len(entries))
		for _, e := range entries {
			out = append(out, map[string]any{"name": e.Name(), "isDir": e.IsDir()})
		}
		writeJSON(conn, out)
	default:
		writeHTTP(conn, 404, "Not Found", []byte(`{"error":"not found"}`))
	}
}

func parseQueryDir(q string) string {
	for _, kv := range strings.Split(q, "&") {
		if strings.HasPrefix(kv, "dir=") {
			return kv[4:]
		}
	}
	return ""
}

func writeJSON(conn net.Conn, v any) {
	b, _ := json.Marshal(v)
	writeHTTP(conn, 200, "OK", b)
}

func writeHTTP(conn net.Conn, code int, status string, body []byte, ct ...string) {
	contentType := "application/json"
	if len(ct) > 0 && ct[0] != "" {
		contentType = ct[0]
	}
	hdr := fmt.Sprintf("HTTP/1.1 %d %s\r\nContent-Type: %s\r\nContent-Length: %d\r\nConnection: close\r\n\r\n", code, status, contentType, len(body))
	_, _ = conn.Write([]byte(hdr))
	_, _ = conn.Write(body)
}
