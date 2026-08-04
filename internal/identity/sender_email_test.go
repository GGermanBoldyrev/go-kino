package identity

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/GGermanBoldyrev/go-kino/internal/template"
)

type fakeMailer struct {
	to, subject, body string
	err               error
	calls             int
}

func (m *fakeMailer) SendHTML(_ context.Context, to, subject, htmlBody string) error {
	m.calls++
	m.to, m.subject, m.body = to, subject, htmlBody
	return m.err
}

func TestEmailVerificationCodeSender(t *testing.T) {
	if err := template.Init(); err != nil {
		t.Fatalf("template.Init: %v", err)
	}

	t.Run("renders the code and the configured TTL", func(t *testing.T) {
		mail := &fakeMailer{}
		s := NewEmailVerificationCodeSender(mail, 20*time.Minute)

		if err := s.SendVerificationCode(context.Background(), "user@kino.dom", "123456"); err != nil {
			t.Fatalf("SendVerificationCode: %v", err)
		}
		if mail.calls != 1 || mail.to != "user@kino.dom" || mail.subject == "" {
			t.Errorf("mail = %+v, want one message to the user with a subject", mail)
		}
		if !strings.Contains(mail.body, "123456") {
			t.Errorf("body %q does not contain the code", mail.body)
		}
		if !strings.Contains(mail.body, "20") {
			t.Errorf("body %q does not reflect the 20-minute TTL", mail.body)
		}
	})

	t.Run("mailer error propagates", func(t *testing.T) {
		mail := &fakeMailer{err: errors.New("smtp down")}
		s := NewEmailVerificationCodeSender(mail, 15*time.Minute)

		if err := s.SendVerificationCode(context.Background(), "user@kino.dom", "123456"); err == nil {
			t.Error("SendVerificationCode = nil, want the mailer error")
		}
	})
}
