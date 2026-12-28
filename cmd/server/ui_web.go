//go:build web
package main

import (
	"embed"
	"fmt"
	"net/http"
	"os"
	"strings"
	webviewdbg "github.com/x2v0/webview-dbg"
)

//go:embed ui/*
var uiFS embed.FS

func setupUI(mux *http.ServeMux, token string, dev bool, uiDir string) {
	mux.HandleFunc("/api/dev-version", func(w http.ResponseWriter, r *http.Request) {
		if !dev {
			w.Write([]byte("static"))
			return
		}
		st, err := os.Stat(uiDir + "/index.html")
		if err != nil {
			w.Write([]byte("no-ui"))
			return
		}
		fmt.Fprintf(w, "%d", st.ModTime().UnixNano())
	})
	mux.HandleFunc("/ui/debug.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript")
		w.Write([]byte(webviewdbg.JS()))
	})

	if dev {
		fs := http.FileServer(http.Dir(uiDir))
		mux.Handle("/ui/", http.StripPrefix("/ui/", fs))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/" {
				http.NotFound(w, r)
				return
			}
			data, err := os.ReadFile(uiDir + "/index.html")
			if err != nil {
				http.Error(w, "UI not found", http.StatusInternalServerError)
				return
			}
			html := strings.Replace(string(data), "</head>", fmt.Sprintf("<script>window.API_TOKEN = '%s';</script><script>window.GOSHELL_DEV = true;</script></head>", token), 1)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(html))
		})
		return
	}
	mux.Handle("/ui/", http.FileServer(http.FS(uiFS)))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		data, err := uiFS.ReadFile("ui/index.html")
		if err != nil {
			http.Error(w, "UI not found", http.StatusInternalServerError)
			return
		}
		html := strings.Replace(string(data), "</head>", fmt.Sprintf("<script>window.API_TOKEN = '%s';</script></head>", token), 1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(html))
	})
}
