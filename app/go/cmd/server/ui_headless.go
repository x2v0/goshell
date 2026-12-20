//go:build !web
package main

import "net/http"

func setupUI(mux *http.ServeMux, token string, dev bool, uiDir string) {
	mux.HandleFunc("/api/dev-version", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("static"))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("goshell headless server running\n"))
	})
}
