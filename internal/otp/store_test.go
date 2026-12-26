package otp

import (
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/redis/go-redis/v9"
)

// Нужен отдельный Redis: TEST_REDIS_ADDR=localhost:6379 go test ./internal/otp
func newTestStore(t *testing.T) *Store {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("TEST_REDIS_ADDR не задан")
	}

	rdb := redis.NewClient(&redis.Options{Addr: addr})
	clean := func() {
		rdb.Del(context.Background(), codeKey("a@otp.test"), attemptsKey("a@otp.test"),
			cooldownKey("a@otp.test"), cooldownKey("b@otp.test"), codeKey("b@otp.test"),
			attemptsKey("b@otp.test"), ipKey("test-ip"))
	}
	clean()
	t.Cleanup(func() {
		clean()
		_ = rdb.Close()
	})

	return NewStore(rdb)
}

func TestCooldownAndReset(t *testing.T) {
	s, ctx := newTestStore(t), context.Background()

	if _, err := s.Issue(ctx, "a@otp.test", "test-ip"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Issue(ctx, "a@otp.test", "test-ip"); !errors.Is(err, ErrTooSoon) {
		t.Fatalf("second Issue: err = %v, want ErrTooSoon", err)
	}

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := s.ResetCooldown(canceled, "a@otp.test"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Issue(ctx, "a@otp.test", "test-ip"); err != nil {
		t.Fatalf("Issue after reset: %v", err)
	}
}

func TestIPLimit(t *testing.T) {
	s, ctx := newTestStore(t), context.Background()

	for range ipLimit {
		if err := s.checkIP(ctx, "test-ip"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Issue(ctx, "b@otp.test", "test-ip"); !errors.Is(err, ErrTooSoon) {
		t.Fatalf("err = %v, want ErrTooSoon", err)
	}
	if ttl := s.rdb.TTL(ctx, ipKey("test-ip")).Val(); ttl <= 0 || ttl > ipWindow {
		t.Errorf("ttl = %v", ttl)
	}
}

func TestVerifyUsesCodeOnce(t *testing.T) {
	s, ctx := newTestStore(t), context.Background()

	code, err := s.Issue(ctx, "a@otp.test", "test-ip")
	if err != nil {
		t.Fatal(err)
	}

	var ok atomic.Int32
	var wg sync.WaitGroup
	for range maxAttempts {
		wg.Go(func() {
			if s.Verify(ctx, "a@otp.test", code) == nil {
				ok.Add(1)
			}
		})
	}
	wg.Wait()

	if ok.Load() != 1 {
		t.Errorf("успешных проверок = %d, want 1", ok.Load())
	}
}
