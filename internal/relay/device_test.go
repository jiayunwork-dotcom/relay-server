package relay

import "testing"

func TestNewDevice_DefaultSendBuffer(t *testing.T) {
	d := NewDevice("dev-1")
	if cap(d.SendChan) != DefaultSendBuffer {
		t.Fatalf("SendChan cap=%d, want %d", cap(d.SendChan), DefaultSendBuffer)
	}
}
