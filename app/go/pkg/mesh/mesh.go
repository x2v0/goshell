// Package mesh — Yggdrasil mesh-связь (кубик goshell).
// Compile-time: без stc-go. Для deepsick (runtime) — plugin.go.
package mesh

import (
	"sync"

	ygg "github.com/svanichkin/ygg"
)

// Node — обёртка над *ygg.Node (глобальный singleton, как shellCfg).
type Node struct {
	mu   sync.RWMutex
	node *ygg.Node
	addr string
}

var (
	mu       sync.RWMutex
	instance *Node
)

// Init запускает Yggdrasil-нод (без stc-go, compile-time).
// Возвращает *Node или ошибку. Повторный вызов — возвращает существующий.
func Init() (*Node, error) {
	mu.Lock()
	defer mu.Unlock()
	if instance != nil {
		return instance, nil
	}
	n, err := ygg.New("")
	if err != nil {
		return nil, err
	}
	instance = &Node{node: n, addr: n.Core.Address().String()}
	return instance, nil
}

// Close останавливает нод.
func Close() error {
	mu.Lock()
	defer mu.Unlock()
	if instance == nil {
		return nil
	}
	err := instance.node.Close()
	instance = nil
	return err
}

// Get возвращает текущий нод (nil, если не запущен).
func Get() *Node {
	mu.RLock()
	defer mu.RUnlock()
	return instance
}

// Status — статус для MCP/HTTP.
func (n *Node) Status() map[string]any {
	n.mu.RLock()
	defer n.mu.RUnlock()
	if n.node == nil {
		return map[string]any{"ok": false}
	}
	return map[string]any{
		"ok":        true,
		"address":   n.addr,
		"connected": n.node.Connected(),
	}
}

// SetLAN — включить/выключить LAN discovery.
func SetLAN(enabled bool, password string) error {
	n := Get()
	if n == nil || n.node == nil {
		return ygg.ErrNotConnected
	}
	return n.node.SetLAN(enabled, password)
}

// SetDirect — включить/выключить direct links.
func SetDirect(enabled bool) {
	n := Get()
	if n == nil || n.node == nil {
		return
	}
	n.node.SetDirect(enabled)
}

// AllowDirect — разрешить direct с пиром (возвращает undo).
func AllowDirect(peerIPv6 string) func() {
	n := Get()
	if n == nil || n.node == nil {
		return func() {}
	}
	return n.node.AllowDirect(peerIPv6)
}

// StartDirect — начать direct с пиром (возвращает stop).
func StartDirect(peerIPv6 string) func() {
	n := Get()
	if n == nil || n.node == nil {
		return func() {}
	}
	return n.node.StartDirect(peerIPv6)
}
