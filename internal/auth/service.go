package auth

import (
	"context"
	"fmt"

	"github.com/dorsone/gogram/internal/user"
)

type codeStore interface {
	Issue(ctx context.Context, email string) (string, error)
	Verify(ctx context.Context, email, code string) error
}

type mailer interface {
	Send(to, subject, body string) error
}

type userStore interface {
	ExistsByEmail(ctx context.Context, email string) (bool, error)
}

type Service struct {
	codes codeStore
	mail  mailer
	users userStore
}

func NewService(codes codeStore, mail mailer, users userStore) *Service {
	return &Service{
		codes: codes,
		mail:  mail,
		users: users,
	}
}

func (s *Service) StartEmail(ctx context.Context, rawEmail string) error {
	email, err := user.NormalizeEmail(rawEmail)
	if err != nil {
		return err
	}

	code, err := s.codes.Issue(ctx, email)
	if err != nil {
		return err
	}

	body := fmt.Sprintf("Your GoGram code: %s\n\nIt expires in 5 minutes.", code)
	if err := s.mail.Send(email, "GoGram verification code", body); err != nil {
		return fmt.Errorf("send code: %w", err)
	}

	return nil
}

func (s *Service) VerifyEmail(ctx context.Context, rawEmail, code string) (string, bool, error) {
	email, err := user.NormalizeEmail(rawEmail)
	if err != nil {
		return "", false, err
	}

	if err := s.codes.Verify(ctx, email, code); err != nil {
		return "", false, err
	}

	registered, err := s.users.ExistsByEmail(ctx, email)
	if err != nil {
		return "", false, err
	}

	return email, registered, nil
}
