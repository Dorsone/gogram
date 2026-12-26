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
}

type mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

type Service struct {
	codes codeIssuer
	mail  mailer
}

func NewService(codes codeIssuer, mail mailer) *Service {
	return &Service{
		codes: codes,
		mail:  mail,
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
