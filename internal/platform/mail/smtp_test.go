package mail

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestSendStopsOnSilentServer(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	start := time.Now()
	if err := NewSMTP(l.Addr().String(), "a@b.c").Send(ctx, "d@e.f", "s", "b"); err == nil {
		t.Fatal("Send: want error, got nil")
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("Send took %v, want about 200ms", d)
	}
}
