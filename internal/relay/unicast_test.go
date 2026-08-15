package relay

import "testing"

func TestDeliverUnicast_DeliversToRecipient(t *testing.T) {
	a := NewDevice("a")
	b := NewDevice("b")
	devices := map[string]*Device{"a": a, "b": b}
	payload := []byte(`{"type":"ping"}`)

	DeliverUnicast(devices, "a", "b", payload)

	if len(b.SendChan) != 1 {
		t.Fatalf("recipient b should receive unicast, got %d messages", len(b.SendChan))
	}
	if len(a.SendChan) != 0 {
		t.Fatalf("sender a should not receive unicast, got %d messages", len(a.SendChan))
	}
}
