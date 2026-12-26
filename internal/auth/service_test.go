package auth

import (
	"context"
	"errors"
	"testing"
)

type fakeCodes struct{ resets int }

func (f *fakeCodes) Issue(context.Context, string, string) (string, error) { return "123456", nil }

func (f *fakeCodes) ResetCooldown(context.Context, string) error {
	f.resets++
	return nil
}

type fakeMailer struct{ err error }

func (f fakeMailer) Send(context.Context, string, string, string) error { return f.err }

func TestStartEmailResetsCooldownOnlyOnSendError(t *testing.T) {
	errSend := errors.New("smtp down")

	for _, tt := range []struct {
		err    error
		resets int
	}{{nil, 0}, {errSend, 1}} {
		codes := &fakeCodes{}
		err := NewService(codes, fakeMailer{tt.err}).StartEmail(context.Background(), "a@b.c", "127.0.0.1")

		if !errors.Is(err, tt.err) {
			t.Errorf("err = %v, want %v", err, tt.err)
		}
		if codes.resets != tt.resets {
			t.Errorf("resets = %d, want %d", codes.resets, tt.resets)
		}
	}
}
