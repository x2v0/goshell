package main

import "sync"

type idemResult struct {
	status int
	body   string
}

var (
	idemMu    sync.Mutex
	idemLog   = map[string]idemResult{}
	idemOrder []string
	idemMax   = 100
)

func idemGet(id string) (idemResult, bool) {
	idemMu.Lock()
	defer idemMu.Unlock()
	r, ok := idemLog[id]
	return r, ok
}

func idemPut(id string, r idemResult) {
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
