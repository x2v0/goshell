package events

import (
	"sync"
	"time"
)

func nowUnix() int64 { return time.Now().Unix() }

type Event struct {
	ID    int64  `json:"id"`
	Topic string `json:"topic"`
	TS    int64  `json:"ts"`
	Data  any    `json:"data"`
}

type Bus struct {
	mu      sync.Mutex
	subs    map[string][]chan Event
	ring    []Event
	ringMax int
	nextID  int64
}

func NewBus(ringMax int) *Bus {
	return &Bus{
		subs:    make(map[string][]chan Event),
		ringMax: ringMax,
	}
}

func (b *Bus) Emit(topic string, data any) Event {
	b.mu.Lock()
	b.nextID++
	e := Event{ID: b.nextID, Topic: topic, TS: nowUnix(), Data: data}
	b.ring = append(b.ring, e)
	if len(b.ring) > b.ringMax {
		b.ring = b.ring[len(b.ring)-b.ringMax:]
	}
	subs := append([]chan Event{}, b.subs[topic]...)
	if topic != "*" {
		subs = append(subs, b.subs["*"]...)
	}
	b.mu.Unlock()
	seen := make(map[chan Event]bool, len(subs))
	for _, ch := range subs {
		if seen[ch] {
			continue
		}
		seen[ch] = true
		select {
		case ch <- e:
		default:
		}
	}
	return e
}

func (b *Bus) Subscribe(topics []string, lastID int64) (<-chan Event, func()) {
	ch := make(chan Event, 32)
	b.mu.Lock()
	for _, t := range topics {
		if t == "" {
			continue
		}
		b.subs[t] = append(b.subs[t], ch)
		if lastID > 0 {
			for _, e := range b.ring {
				match := (t == "*") || (e.Topic == t)
				if match && e.ID > lastID {
					select {
					case ch <- e:
					default:
					}
				}
			}
		}
	}
	b.mu.Unlock()
	unsub := func() {
		b.mu.Lock()
		for _, t := range topics {
			list := b.subs[t]
			for i, c := range list {
				if c == ch {
					b.subs[t] = append(list[:i], list[i+1:]...)
					break
				}
			}
		}
		b.mu.Unlock()
	}
	return ch, unsub
}

// EventType — метаданные типа события (топик + Go-тип Data).
type EventType struct {
	Topic   string `json:"topic"`
	Data    string `json:"data"`
	Comment string `json:"comment,omitempty"`
}

var eventTypes = []EventType{}
var eventTypesMu sync.Mutex

// RegisterEventType — добавить тип события (dedup по Topic).
func RegisterEventType(t EventType) {
	eventTypesMu.Lock()
	defer eventTypesMu.Unlock()
	for _, e := range eventTypes {
		if e.Topic == t.Topic {
			return
		}
	}
	eventTypes = append(eventTypes, t)
}

// EventTypes — копия реестра типов событий.
func EventTypes() []EventType {
	eventTypesMu.Lock()
	defer eventTypesMu.Unlock()
	out := make([]EventType, len(eventTypes))
	copy(out, eventTypes)
	return out
}

func init() {
	RegisterEventType(EventType{Topic: "file", Data: "FileEvent", Comment: "file saved (path)"})
	RegisterEventType(EventType{Topic: "log", Data: "LogEvent", Comment: "log line"})
	RegisterEventType(EventType{Topic: "build", Data: "BuildEvent", Comment: "build result"})
	RegisterEventType(EventType{Topic: "repo", Data: "RepoEvent", Comment: "repo change"})
	RegisterEventType(EventType{Topic: "ui.error", Data: "UIErrorEvent", Comment: "UI error boundary"})
	RegisterEventType(EventType{Topic: "android.battery", Data: "AndroidBatteryEvent", Comment: "android battery status"})
	RegisterEventType(EventType{Topic: "android.network", Data: "AndroidNetworkEvent", Comment: "android wifi/network info"})
	RegisterEventType(EventType{Topic: "android.theme", Data: "AndroidThemeEvent", Comment: "android theme (dark/light)"})
	RegisterEventType(EventType{Topic: "android.screen-lock", Data: "AndroidScreenLockEvent", Comment: "android screen lock state"})
	RegisterEventType(EventType{Topic: "android.low-memory", Data: "AndroidLowMemoryEvent", Comment: "android low memory flag"})
}
