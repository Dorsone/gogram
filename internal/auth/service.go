package auth

import (
	"context"
	"fmt"

	"github.com/dorsone/gogram/internal/user"
)

type codeIssuer interface {
	Issue(ctx context.Context, email string) (string, error)
}

type mailer interface {
	Send(to, subject, body string) error
}

type Service struct {
	codes codeIssuer
	mail mailer
}

func NewService(codes codeIssuer, mail mailer) *Service {
	return &Service{
		codes: codes,
		mail: mail,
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
