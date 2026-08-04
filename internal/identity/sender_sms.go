package identity

import (
	"context"

	"github.com/rs/zerolog/log"
)

type SMSVerificationCodeSender struct{}

func NewSMSVerificationCodeSender() *SMSVerificationCodeSender {
	return &SMSVerificationCodeSender{}
}

func (s *SMSVerificationCodeSender) SendVerificationCode(_ context.Context, to, _ string) error {
	log.Info().Str("phone", to).Msg("mock SMS: verification code would be sent")
	return nil
}
