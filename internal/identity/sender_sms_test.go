package identity

import (
	"context"
	"testing"
)

func TestSMSVerificationCodeSender(t *testing.T) {
	t.Parallel()

	s := NewSMSVerificationCodeSender()
	if err := s.SendVerificationCode(context.Background(), "+79991234567", "123456"); err != nil {
		t.Errorf("SendVerificationCode = %v, want nil from the mock", err)
	}
}
