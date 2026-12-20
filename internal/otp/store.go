package otp

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	codeTTL = 5 * time.Minute
	cooldown = 60 * time.Second
	maxAttempts = 5
)

var (
	ErrTooSoon = errors.New("code requested too often")
	ErrInvalidCode = errors.New("invalid or expired code")
	ErrTooManyAttempts = errors.New("too many attempts")
)

type Store struct {
	rdb *redis.Client
}

func NewStore(rdb *redis.Client) *Store {
	return &Store{rdb: rdb}
}


func (s *Store) Issue(ctx context.Context, email string) (string, error) {
	ok, err := s.rdb.SetNX(ctx, cooldownKey(email), 1, cooldown).Result()
	if err != nil {
		return "", fmt.Errorf("set cooldown: %w", err)
	}

	if !ok {
		return "", ErrTooSoon
	}

	code, err := generateCode()
	if err != nil {
		return "", err
	}

	_, err = s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.Set(ctx, codeKey(email), hashCode(code), codeTTL)
		p.Del(ctx, attemptsKey(email))
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("save code: %w", err)
	}

	return code, nil
}

func (s *Store) Verify(ctx context.Context, email, code string) error {
	var attempts *redis.IntCmd
	_, err := s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		attempts = p.Incr(ctx, attemptsKey(email))
		p.Expire(ctx, attemptsKey(email), codeTTL)
		return nil
	})
	if err != nil {
		return fmt.Errorf("count attempt: %w", err)
	}
	if attempts.Val() > maxAttempts {
		return ErrTooManyAttempts
	}

	stored, err := s.rdb.Get(ctx, codeKey(email)).Result()
	if errors.Is(err, redis.Nil) {
		return ErrInvalidCode
	}
	if err != nil {
		return fmt.Errorf("get code: %w", err)
	}

	if subtle.ConstantTimeCompare([]byte(stored), []byte(hashCode(code))) != 1 {
		return ErrInvalidCode
	}

	if err := s.rdb.Del(ctx, codeKey(email), attemptsKey(email)).Err(); err != nil {
		return fmt.Errorf("delete code: %w", err)
	}

	return nil
}

func hashCode(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}

func generateCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", fmt.Errorf("generate code: %w", err)
	}

	return fmt.Sprintf("%06d", n.Int64()), nil
}

func codeKey(email string) string {
	return "otp:code:" + email
}

func attemptsKey(email string) string {
	return "otp:attempts:" + email
}

func cooldownKey(email string) string {
	return "otp:cooldown:" + email
}
