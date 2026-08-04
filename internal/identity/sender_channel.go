package identity

import (
	"context"
	"fmt"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

type singleChannelSender interface {
	SendVerificationCode(ctx context.Context, to, code string) error
}

type ChannelSender struct {
	email singleChannelSender
	sms   singleChannelSender
}

func NewChannelSender(email, sms singleChannelSender) *ChannelSender {
	return &ChannelSender{email: email, sms: sms}
}

func (s *ChannelSender) Send(ctx context.Context, c domain.Contact, code string) error {
	switch c.Channel {
	case domain.ChannelEmail:
		return s.email.SendVerificationCode(ctx, c.Value, code)
	case domain.ChannelPhone:
		return s.sms.SendVerificationCode(ctx, c.Value, code)
	default:
		return fmt.Errorf("identity: unknown verification channel %q", c.Channel)
	}
}
