package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/x2v0/goshell/pkg/events"
	"github.com/x2v0/goshell/pkg/mcp"
)

// registerEventsTools — emit_event, wait_for_event (Bus).
func registerEventsTools(m *mcp.MCP, bus *events.Bus) {
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "emit_event",
			Description: "Emit an event to the Bus (topic, data?).",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"topic"},
				"properties": map[string]any{
					"topic": map[string]any{"type": "string"},
					"data":  map[string]any{"description": "any JSON value"},
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Topic string `json:"topic"`
				Data  any    `json:"data"`
			}
			if err := json.Unmarshal(args, &a); err != nil || a.Topic == "" {
				return toolErr(fmt.Errorf("topic is required")), nil
			}
			ev := bus.Emit(a.Topic, a.Data)
			b, _ := json.Marshal(ev)
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})
	m.Register(mcp.Tool{
		ToolSpec: mcp.ToolSpec{
			Name:        "wait_for_event",
			Description: "Wait for events on a topic (topic?, lastId?, timeout?). Returns {events: [...], timed_out: bool}.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"topic":   map[string]any{"type": "string", "description": "topic (default: *, wildcard)"},
					"lastId":  map[string]any{"type": "integer", "description": "replay from ring after this ID"},
					"timeout": map[string]any{"type": "string", "description": "e.g. 5s (default), max 30s"},
				},
			},
		},
		Handler: func(ctx context.Context, args json.RawMessage) (any, error) {
			var a struct {
				Topic   string `json:"topic"`
				LastID  int64  `json:"lastId"`
				Timeout string `json:"timeout"`
			}
			if len(args) > 0 {
				_ = json.Unmarshal(args, &a)
			}
			if a.Topic == "" {
				a.Topic = "*"
			}
			timeout := 5 * time.Second
			if a.Timeout != "" {
				d, err := time.ParseDuration(a.Timeout)
				if err != nil || d <= 0 {
					return toolErr(fmt.Errorf("invalid timeout: %s", a.Timeout)), nil
				}
				if d > 30*time.Second {
					d = 30 * time.Second
				}
				timeout = d
			}
			ch, unsub := bus.Subscribe([]string{a.Topic}, a.LastID)
			defer unsub()
			wctx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()
			evs := []events.Event{}
			timedOut := false
		loop:
			for {
				select {
				case e := <-ch:
					evs = append(evs, e)
					for {
						select {
						case e := <-ch:
							evs = append(evs, e)
							if len(evs) >= 100 {
								break loop
							}
						default:
							break loop
						}
					}
				case <-wctx.Done():
					timedOut = true
					break loop
				}
			}
			b, _ := json.Marshal(map[string]any{"events": evs, "timed_out": timedOut})
			return mcp.ToolResult{Content: []mcp.ToolContent{{Type: "text", Text: string(b)}}}, nil
		},
	})
}
