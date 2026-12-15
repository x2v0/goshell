package main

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

func (b *Bus) Emit(topic string, data any) {
	b.mu.Lock()
	b.nextID++
	e := Event{ID: b.nextID, Topic: topic, TS: nowUnix(), Data: data}
	b.ring = append(b.ring, e)
	if len(b.ring) > b.ringMax {
		b.ring = b.ring[len(b.ring)-b.ringMax:]
	}
	subs := b.subs[topic]
	b.mu.Unlock()
	for _, ch := range subs {
		select {
		case ch <- e:
		default:
		}
	}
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
				if e.Topic == t && e.ID > lastID {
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
