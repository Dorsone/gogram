package mail

import (
	"fmt"
	"net/smtp"
	"strings"
)

type SMTP struct {
	addr string
	from string
}

func NewSMTP(addr, from string) *SMTP {
	return &SMTP{addr: addr, from: from}
}

func (m *SMTP) Send(to, subject, body string) error {
	msg := strings.Join([]string{
		"From: " + m.from,
		"To: " + to,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\r\n")

	if err := smtp.SendMail(m.addr, nil, m.from, []string{to}, []byte(msg)); err != nil {
		return fmt.Errorf("send mail: %w", err)
	}

	return nil
}
