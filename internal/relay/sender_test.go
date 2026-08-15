package relay

import "testing"

func TestApplySender_OverwritesClientFrom(t *testing.T) {
	msg := &Message{Type: "ping", From: "spoofed"}
	ApplySender(msg, "device-real")
	if msg.From != "device-real" {
		t.Fatalf("From=%q, want device-real", msg.From)
	}
}
