package user

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)
var usernameRe = regexp.MustCompile(`^[a-z0-9_]{3,32}$`)
type RegisterInput struct {
	VerificationToken string `json:"verification_token"`
	Name              string `json:"name"`
	Username          string `json:"username"`
	Password          string `json:"password"`
}

type store interface {
	Create(ctx context.Context, email string, name string, username string, passwordHash string) (User, error)
	Search(ctx context.Context, query string) ([]SearchItem, error)
	GetByUsername(ctx context.Context, username string) (Profile, error)
}

type tokenConsumer interface {
	ConsumeVerifiedToken(ctx context.Context, token string) (string, error)
}

type Service struct {
	store  store
	tokens tokenConsumer
}

func NewService(store store, tokens tokenConsumer) *Service {
	return &Service{
		store:  store,
		tokens: tokens,
	}
}

func (s *Service) Register(ctx context.Context, in RegisterInput) (User, error) {
	name := strings.TrimSpace(in.Name)
	if n := utf8.RuneCountInString(name); n < 1 || n > 64 {
		return User{}, ErrInvalidName
	}
	username := strings.ToLower(strings.TrimSpace(in.Username))
	if !usernameRe.MatchString(username) {
		return User{}, ErrInvalidUsername
	}
	if len(in.Password) < 8 || len(in.Password) > 72 {
		return User{}, ErrInvalidPassword
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}

	email, err := s.tokens.ConsumeVerifiedToken(ctx, in.VerificationToken)
	if err != nil {
		return User{}, err
	}

	return s.store.Create(ctx, email, name, username, string(hash))
}
func (s *Service) Search(ctx context.Context, rawQuery string) ([]SearchItem, error) {
	q := strings.TrimSpace(rawQuery)
	if q == "" {
		return []SearchItem{}, nil
	}
	return s.store.Search(ctx, q)
}

func (s *Service) GetByUsername(ctx context.Context, rawUsername string) (Profile, error) {
	username := strings.ToLower(strings.TrimSpace(rawUsername))
	if username == "" {
		return Profile{}, ErrUserNotFound
	}
	return s.store.GetByUsername(ctx, username)
}
