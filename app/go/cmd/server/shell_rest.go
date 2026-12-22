//go:build rw

package main

import (
	"encoding/json"
	"net/http"
	"time"
)

func init() {
	initShellRestFn = initShellRest
}

// initShellRest — POST /shell handler: whitelist, deny, cwd, timeout (via shellExec).
func initShellRest(shCfg *shellCfg) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var a struct {
			Cmd     string   `json:"cmd"`
			Args    []string `json:"args"`
			Cwd     string   `json:"cwd"`
			Timeout float64  `json:"timeout"`
		}
		if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
			shellRestErr(w, http.StatusBadRequest, "invalid json")
			return
		}
		if a.Cmd == "" {
			shellRestErr(w, http.StatusBadRequest, "cmd is required")
			return
		}
		var to time.Duration
		if a.Timeout > 0 {
			to = time.Duration(a.Timeout * float64(time.Second))
		}
		res, err := shellExec(r.Context(), shCfg, a.Cmd, a.Args, a.Cwd, to)
		if err != nil {
			status := http.StatusBadRequest
			if err.Error() == "shell disabled (use -allow-shell)" {
				status = http.StatusForbidden
			}
			shellRestErr(w, status, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
	}
}

func shellRestErr(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
