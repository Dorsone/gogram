package otp

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	codeTTL     = 5 * time.Minute
	cooldown    = 60 * time.Second
	maxAttempts = 5
	verifiedTTL = 15 * time.Minute

	ipLimit  = 5
	ipWindow = 60 * time.Second
)

var (
	ErrTooSoon         = errors.New("code requested too often")
	ErrInvalidCode     = errors.New("invalid or expired code")
	ErrTooManyAttempts = errors.New("too many attempts")
	ErrInvalidToken = errors.New("invalid or expired verification token")
)

type Store struct {
	rdb *redis.Client
}

func NewStore(rdb *redis.Client) *Store {
	return &Store{rdb: rdb}
}

func (s *Store) Issue(ctx context.Context, email, ip string) (string, error) {
	if err := s.checkIP(ctx, ip); err != nil {
		return "", err
	}

	ok, err := s.rdb.SetNX(ctx, cooldownKey(email), 1, cooldown).Result()
	if err != nil {
		return "", fmt.Errorf("set cooldown: %w", err)
	}

	if !ok {
		return "", ErrTooSoon
	}

	code, err := s.saveNewCode(ctx, email)
	if err != nil {
		return "", errors.Join(err, s.ResetCooldown(ctx, email))
	}

	return code, nil
}

// ResetCooldown снимает паузу, даже если запрос клиента уже отменен.
func (s *Store) ResetCooldown(ctx context.Context, email string) error {
	if err := s.rdb.Del(context.WithoutCancel(ctx), cooldownKey(email)).Err(); err != nil {
		return fmt.Errorf("reset cooldown: %w", err)
	}

	return nil
}

func (s *Store) checkIP(ctx context.Context, ip string) error {
	var count *redis.IntCmd
	_, err := s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		count = p.Incr(ctx, ipKey(ip))
		p.ExpireNX(ctx, ipKey(ip), ipWindow)
		return nil
	})
	if err != nil {
		return fmt.Errorf("count ip requests: %w", err)
	}
	if count.Val() > ipLimit {
		return ErrTooSoon
	}

	return nil
}

func (s *Store) saveNewCode(ctx context.Context, email string) (string, error) {
	code, err := generateCode()
	if err != nil {
		return "", err
	}

	_, err = s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.Set(ctx, codeKey(email), hash(code), codeTTL)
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

	if subtle.ConstantTimeCompare([]byte(stored), []byte(hash(code))) != 1 {
		return ErrInvalidCode
	}

	// код использует только тот запрос, который его удалил
	deleted, err := s.rdb.Del(ctx, codeKey(email)).Result()
	if err != nil {
		return fmt.Errorf("delete code: %w", err)
	}
	if deleted == 0 {
		return ErrInvalidCode
	}

	return nil
}

func (s *Store) IssueVerificationToken(ctx context.Context, email string) (string, error) {
	b := make([]byte, 32)

	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}

	token := base64.RawURLEncoding.EncodeToString(b)

	if err := s.rdb.Set(ctx, verifiedKey(token), email, verifiedTTL).Err(); err != nil {
		return "", fmt.Errorf("save token: %w", err)
	}

	return token, nil
}

func (s *Store) ConsumeVerifiedToken(ctx context.Context, token string) (string, error) {
	email, err := s.rdb.GetDel(ctx, verifiedKey(token)).Result()

	if errors.Is(err, redis.Nil) {
		return "", ErrInvalidToken
	}

	if err != nil {
		return "", fmt.Errorf("consume token: %w", err)
	}

	return email, nil
}

func hash(code string) string {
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

func verifiedKey(token string) string {
	return "otp:verified:" + hash(token)
}

func attemptsKey(email string) string {
	return "otp:attempts:" + email
}

func ipKey(ip string) string {
	return "otp:ip:" + ip
}

func cooldownKey(email string) string {
	return "otp:cooldown:" + email
}
