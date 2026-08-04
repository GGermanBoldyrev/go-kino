package identity

import (
	"context"
	"fmt"
	"time"

	templ "github.com/GGermanBoldyrev/go-kino/internal/template"
	"github.com/GGermanBoldyrev/go-kino/pkg/mailer"
)

type EmailVerificationCodeSender struct {
	mail mailer.Mailer
	ttl  time.Duration
}

func NewEmailVerificationCodeSender(mail mailer.Mailer, ttl time.Duration) *EmailVerificationCodeSender {
	return &EmailVerificationCodeSender{mail: mail, ttl: ttl}
}

func (s *EmailVerificationCodeSender) SendVerificationCode(ctx context.Context, to, code string) error {
	body, err := templ.RenderVerification(code, s.ttl)
	if err != nil {
		return fmt.Errorf("render verification email: %w", err)
	}

	if err := s.mail.SendHTML(ctx, to, "Код подтверждения Kinodom", body); err != nil {
		return fmt.Errorf("send verification email: %w", err)
	}

	return nil
}
