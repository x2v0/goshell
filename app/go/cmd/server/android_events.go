package main

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/x2v0/goshell/app/go/pkg/android-api"
)

// startAndroidEvents polls android-api and emits Android.* events on the Bus.
// Runs until ctx.Done(). interval <= 0 -> 30s default.
func startAndroidEvents(ctx context.Context, api *androidapi.API, bus *Bus, interval time.Duration) {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			emitAndroidEvents(ctx, api, bus)
		}
	}
}

// emitAndroidEvents — один опрос (battery, network, theme, screen-lock, low-memory).
func emitAndroidEvents(ctx context.Context, api *androidapi.API, bus *Bus) {
	if api == nil || bus == nil {
		return
	}
	pairs := []struct {
		topic  string
		method string
	}{
		{"android.battery", "batteryStatus"},
		{"android.network", "wifiInfo"},
		{"android.theme", "theme"},
		{"android.screen-lock", "screenLock"},
		{"android.low-memory", "lowMemory"},
	}
	for _, p := range pairs {
		data, err := api.Call(ctx, p.method, nil)
		if err != nil {
			log.Printf("android event %s: %v", p.topic, err)
			continue
		}
		var v any
		if len(data) > 0 {
			_ = json.Unmarshal(data, &v)
		}
		bus.Emit(p.topic, v)
	}
}
