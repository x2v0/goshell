//go:build android

package androidapi

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// API — JSON-RPC клиент к JavaBridge (Process + stdin/stdout).
// Контракт: {"id":N,"method":"batteryStatus","params":{...}} -> {"id":N,"ok":true,"data":...}
type API struct {
	mu     sync.Mutex
	in     io.Reader
	out    io.Writer
	nextID int64
	pend   map[int64]chan response
	closed bool
}

type request struct {
	ID     int64          `json:"id"`
	Method string         `json:"method"`
	Params map[string]any `json:"params,omitempty"`
}

type response struct {
	ID    int64           `json:"id"`
	OK    bool            `json:"ok"`
	Data  json.RawMessage `json:"data,omitempty"`
	Error string          `json:"error,omitempty"`
}

// New создаёт API поверх stdio процесса (JavaBridge читает stdin, пишет stdout).
func New() *API {
	return &API{
		in:   os.Stdin,
		out:  os.Stdout,
		pend: map[int64]chan response{},
	}
}

// NewWith создаёт API с явными потоками (для тестов).
func NewWith(in io.Reader, out io.Writer) *API {
	return &API{
		in:   in,
		out:  out,
		pend: map[int64]chan response{},
	}
}

// Start читает ответы из in (stdout JavaBridge) и раздаёт по id.
func (a *API) Start(ctx context.Context) {
	go func() {
		r := bufio.NewReader(a.in)
		for {
			line, err := r.ReadBytes('\n')
			if err != nil {
				a.mu.Lock()
				a.closed = true
				for id, ch := range a.pend {
					close(ch)
					delete(a.pend, id)
				}
				a.mu.Unlock()
				return
			}
			var resp response
			if err := json.Unmarshal(line, &resp); err != nil {
				continue
			}
			a.mu.Lock()
			ch, ok := a.pend[resp.ID]
			if ok {
				delete(a.pend, resp.ID)
			}
			a.mu.Unlock()
			if ok {
				ch <- resp
			}
		}
	}()
}

// Call отправляет JSON-RPC запрос и ждёт ответ (до ctx.Done / 30s).
func (a *API) Call(ctx context.Context, method string, params map[string]any) (json.RawMessage, error) {
	id := atomic.AddInt64(&a.nextID, 1)
	ch := make(chan response, 1)
	a.mu.Lock()
	if a.closed {
		a.mu.Unlock()
		return nil, fmt.Errorf("android-api: bridge closed")
	}
	a.pend[id] = ch
	a.mu.Unlock()

	req := request{ID: id, Method: method, Params: params}
	b, _ := json.Marshal(req)
	b = append(b, '\n')
	a.mu.Lock()
	_, err := a.out.Write(b)
	a.mu.Unlock()
	if err != nil {
		a.mu.Lock()
		delete(a.pend, id)
		a.mu.Unlock()
		return nil, fmt.Errorf("android-api: write: %w", err)
	}

	select {
	case resp := <-ch:
		if !resp.OK {
			return nil, fmt.Errorf("android-api: %s: %s", method, resp.Error)
		}
		return resp.Data, nil
	case <-ctx.Done():
		a.mu.Lock()
		delete(a.pend, id)
		a.mu.Unlock()
		return nil, ctx.Err()
	case <-time.After(30 * time.Second):
		a.mu.Lock()
		delete(a.pend, id)
		a.mu.Unlock()
		return nil, fmt.Errorf("android-api: %s: timeout", method)
	}
}

// Methods — 65 методов AndroidAPI (для MCP android_methods / справки).
func Methods() []string {
	return []string{
		"batteryStatus", "wifiInfo", "deviceInfo", "locationLast", "clipboardGet",
		"clipboardSet", "toast", "tts", "vibrate", "torch", "notify", "share",
		"smsSend", "cameraPhoto", "contactsList", "callLogList", "smsList",
		"sensorsList", "sensorRead", "systemInfo", "storageInfo", "networkInfo",
		"telephonyInfo", "displayInfo", "audioInfo", "featuresList", "cameraList",
		"batteryDetailed", "locationDetailed", "localeInfo", "cpuDetail",
		"thermalInfo", "memoryDetail", "wifiDetailed", "bluetoothInfo",
		"displayBrightness", "displayColor", "microphoneList", "kernelInfo",
		"microphoneRecord", "torchBrightness", "sensorStreamStart",
		"sensorStreamStop", "audioVolume", "audioVolumeSet", "audioRinger",
		"audioRingerSet", "wifiScan", "appList", "appLaunch", "netPing",
		"netDns", "netFetch", "calendarEvents", "alarmNext", "filesSave",
		"audioPlay", "audioPlayStop", "ttsVoices", "ttsStop",
		"clipboardWatchStart", "clipboardWatchStop", "locationWatchStart",
		"locationWatchStop", "theme", "screenLock", "lowMemory", "biometrics", "secureStorage", "openURL", "installApk",
	}
}
