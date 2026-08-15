package relay

import "testing"

func TestDeliverBroadcast_SkipsSender(t *testing.T) {
	a := NewDevice("a")
	b := NewDevice("b")
	devices := map[string]*Device{"a": a, "b": b}
	payload := []byte(`{"type":"ping"}`)

	DeliverBroadcast(devices, "a", payload)

	if len(a.SendChan) != 0 {
		t.Fatalf("sender a should not receive broadcast, got %d messages", len(a.SendChan))
	}
	if len(b.SendChan) != 1 {
		t.Fatalf("peer b should receive broadcast, got %d messages", len(b.SendChan))
	}
}
