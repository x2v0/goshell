//go:build !android

package androidapi

import (
	"context"
	"encoding/json"
	"testing"
)

func TestMockBattery(t *testing.T) {
	a := New()
	data, err := a.Call(context.Background(), "batteryStatus", nil)
	if err != nil {
		t.Fatalf("batteryStatus: %v", err)
	}
	var v struct {
		Percentage int  `json:"percentage"`
		Charging   bool `json:"charging"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if v.Percentage != 77 || v.Charging {
		t.Fatalf("unexpected: %+v", v)
	}
}

func TestMockUnknown(t *testing.T) {
	a := New()
	if _, err := a.Call(context.Background(), "nope", nil); err == nil {
		t.Fatal("expected error for unknown method")
	}
}

func TestMethodsCount(t *testing.T) {
	m := Methods()
	if len(m) != 65 {
		t.Fatalf("expected 65 methods, got %d", len(m))
	}
	seen := map[string]bool{}
	for _, name := range m {
		if name == "" {
			t.Fatal("empty method name")
		}
		if seen[name] {
			t.Fatalf("duplicate: %s", name)
		}
		seen[name] = true
	}
}
