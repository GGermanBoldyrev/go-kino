package identity

import (
	"context"
	"errors"
	"testing"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

type recordingSender struct {
	to, code string
	err      error
	calls    int
}

func (r *recordingSender) SendVerificationCode(_ context.Context, to, code string) error {
	r.calls++
	r.to, r.code = to, code
	return r.err
}

func TestChannelSender_Dispatch(t *testing.T) {
	t.Parallel()

	t.Run("email goes to the email sender", func(t *testing.T) {
		t.Parallel()

		email, sms := &recordingSender{}, &recordingSender{}
		s := NewChannelSender(email, sms)

		if err := s.Send(context.Background(), emailContact("user@kino.dom"), "123456"); err != nil {
			t.Fatalf("Send: %v", err)
		}
		if email.calls != 1 || email.to != "user@kino.dom" || email.code != "123456" {
			t.Errorf("email sender = %+v, want the code delivered", email)
		}
		if sms.calls != 0 {
			t.Errorf("sms.calls = %d, want 0", sms.calls)
		}
	})

	t.Run("phone goes to the sms sender", func(t *testing.T) {
		t.Parallel()

		email, sms := &recordingSender{}, &recordingSender{}
		s := NewChannelSender(email, sms)

		if err := s.Send(context.Background(), phoneContact("+79991234567"), "654321"); err != nil {
			t.Fatalf("Send: %v", err)
		}
		if sms.calls != 1 || sms.to != "+79991234567" {
			t.Errorf("sms sender = %+v, want the code delivered", sms)
		}
		if email.calls != 0 {
			t.Errorf("email.calls = %d, want 0", email.calls)
		}
	})

	t.Run("unknown channel errors", func(t *testing.T) {
		t.Parallel()

		s := NewChannelSender(&recordingSender{}, &recordingSender{})
		err := s.Send(context.Background(), domain.Contact{Channel: "carrier-pigeon", Value: "x"}, "1")
		if err == nil {
			t.Error("Send = nil, want an error for an unknown channel")
		}
	})

	t.Run("sender error propagates", func(t *testing.T) {
		t.Parallel()

		boom := errors.New("smtp down")
		s := NewChannelSender(&recordingSender{err: boom}, &recordingSender{})
		if err := s.Send(context.Background(), emailContact("user@kino.dom"), "1"); !errors.Is(err, boom) {
			t.Errorf("Send = %v, want the sender error", err)
		}
	})
}
