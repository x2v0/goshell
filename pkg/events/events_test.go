package events

import "testing"

func TestEventTypes(t *testing.T) {
	ets := EventTypes()
	if len(ets) < 10 {
		t.Fatalf("EventTypes: want >=5, got %d (%v)", len(ets), ets)
	}
	want := map[string]string{
		"file":     "FileEvent",
		"log":      "LogEvent",
		"build":    "BuildEvent",
		"repo":     "RepoEvent",
		"ui.error": "UIErrorEvent",
		"android.battery":      "AndroidBatteryEvent",
		"android.network":      "AndroidNetworkEvent",
		"android.theme":        "AndroidThemeEvent",
		"android.screen-lock":  "AndroidScreenLockEvent",
		"android.low-memory":   "AndroidLowMemoryEvent",
	}
	for topic, dataType := range want {
		found := false
		for _, e := range ets {
			if e.Topic == topic {
				found = true
				if e.Data != dataType {
					t.Errorf("EventType[%s].Data = %q, want %q", topic, e.Data, dataType)
				}
			}
		}
		if !found {
			t.Errorf("EventType %q not found in %v", topic, ets)
		}
	}
}

func TestRegisterEventTypeDedup(t *testing.T) {
	before := len(EventTypes())
	RegisterEventType(EventType{Topic: "file", Data: "X", Comment: "dup"})
	after := len(EventTypes())
	if after != before {
		t.Errorf("RegisterEventType dedup failed: %d -> %d", before, after)
	}
}
