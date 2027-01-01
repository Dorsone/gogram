package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/dorsone/gogram/internal/user"
)

type codeIssuer interface {
	Issue(ctx context.Context, email, ip string) (string, error)
	ResetCooldown(ctx context.Context, email string) error
	Verify(ctx context.Context, email, code string) error
	IssueVerificationToken(ctx context.Context, email string) (string, error)
	ConsumeVerifiedToken(ctx context.Context, token string) (string, error)
}

type mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

type userStore interface {
	ExistsByEmail(ctx context.Context, email string) (bool, error)
}

type Service struct {
	codes codeIssuer
	mail  mailer
	users userStore
}

func NewService(codes codeIssuer, mail mailer, users userStore) *Service {
	return &Service{
		codes: codes,
		mail:  mail,
		users: users,
	}
}

func (s *Service) StartEmail(ctx context.Context, rawEmail, ip string) error {
	email, err := user.NormalizeEmail(rawEmail)
	if err != nil {
		return err
	}

	code, err := s.codes.Issue(ctx, email, ip)
	if err != nil {
		return err
	}

	body := fmt.Sprintf("Your GoGram code: %s\n\nIt expires in 5 minutes.", code)
	if err := s.mail.Send(ctx, email, "GoGram verification code", body); err != nil {
		// письмо не ушло, разрешаем повторить сразу
		return errors.Join(fmt.Errorf("send code: %w", err), s.codes.ResetCooldown(ctx, email))
	}

	return nil
}

type VerifyResult struct {
	Registered        bool   `json:"registered"`
	VerificationToken string `json:"verification_toekn,omitempty"`
}

func (s *Service) VerifyEmail(ctx context.Context, rawEmail, code, ip string) (VerifyResult, error) {
	email, err := user.NormalizeEmail(rawEmail)
	if err != nil {
		return VerifyResult{}, err
	}

	if err := s.codes.Verify(ctx, email, code); err != nil {
		return VerifyResult{}, err
	}

	registered, err := s.users.ExistsByEmail(ctx, email)
	if err != nil {
		return VerifyResult{}, err
	}

	if registered {
		return VerifyResult{Registered: true}, nil
	}

	token, err := s.codes.IssueVerificationToken(ctx, email)
	if err != nil {
		return VerifyResult{}, err
	}

	return VerifyResult{VerificationToken: token}, nil
}
