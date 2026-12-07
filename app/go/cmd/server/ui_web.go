//go:build web
package main

import (
	"embed"
	"fmt"
	"net/http"
	"strings"
)

//go:embed ui/*
var uiFS embed.FS

func setupUI(mux *http.ServeMux, token string) {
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
