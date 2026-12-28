package mcp

import "sync"

// IdemResult — idempotency result (status, body).
type IdemResult struct {
	Status int
	Body   string
}

var (
	idemMu    sync.Mutex
	idemLog   = map[string]IdemResult{}
	idemOrder []string
	idemMax   = 100
)

// IdemGet — get cached result by requestId.
func IdemGet(id string) (IdemResult, bool) {
	idemMu.Lock()
	defer idemMu.Unlock()
	r, ok := idemLog[id]
	return r, ok
}

// IdemPut — store result by requestId (dedup, max 100).
func IdemPut(id string, r IdemResult) {
	idemMu.Lock()
	defer idemMu.Unlock()
	if _, ok := idemLog[id]; ok {
		return
	}
	idemLog[id] = r
	idemOrder = append(idemOrder, id)
	if len(idemOrder) > idemMax {
		old := idemOrder[0]
		idemOrder = idemOrder[1:]
		delete(idemLog, old)
	}
}
