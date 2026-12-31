package user

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

type RegisterInput struct {
	VerificationToken string `json:"verification_token"`
	Name              string `json:"name"`
	Password          string `json:"password"`
}

type store interface {
	Create(ctx context.Context, email string, name string, passwordHash string) (User, error)
	Search(ctx context.Context, search string) ([]UserSummary, error)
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

	return s.store.Create(ctx, email, name, string(hash))
}

func (s *Service) Search(ctx context.Context, search string) ([]UserSummary, error) {
	return s.store.Search(ctx, search)
}
