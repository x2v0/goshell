package events

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// SSEHandler — /api/events: SSE + long-poll (?wait=25s).
func SSEHandler(bus *Bus) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
	}
}
