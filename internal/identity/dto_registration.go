package identity

import (
	"time"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

func contactFrom(email, phone string) (domain.Contact, error) {
	switch {
	case email != "" && phone == "":
		return domain.Contact{Channel: domain.ChannelEmail, Value: email}, nil
	case phone != "" && email == "":
		return domain.Contact{Channel: domain.ChannelPhone, Value: phone}, nil
	default:
		return domain.Contact{}, domain.Invalid("contact", "provide exactly one of email or phone")
	}
}

type registerRequest struct {
	Email                string `json:"email"                 validate:"omitempty,email"           example:"user@example.com"`
	Phone                string `json:"phone"                 validate:"omitempty,e164"            example:"+79161234567"`
	Password             string `json:"password"              validate:"required,min=8"            example:"s3cret-passw0rd"`
	PasswordConfirmation string `json:"password_confirmation" validate:"required,eqfield=Password" example:"s3cret-passw0rd"`
	DataPolicy           bool   `json:"data_policy"           validate:"required,eq=true"          example:"true"`
	Notifications        bool   `json:"notifications"                                              example:"true"`
}

func (r registerRequest) toInput(c domain.Contact) RegisterInput {
	return RegisterInput{
		Contact:       c,
		Password:      r.Password,
		DataPolicy:    r.DataPolicy,
		Notifications: r.Notifications,
	}
}

type verifyRequest struct {
	Email string `json:"email" validate:"omitempty,email" example:"user@example.com"`
	Phone string `json:"phone" validate:"omitempty,e164"  example:"+79161234567"`
	Code  string `json:"code"  validate:"required,len=6"  example:"123456"`
}

func (r verifyRequest) toInput(c domain.Contact) VerifyInput {
	return VerifyInput{Contact: c, Code: r.Code}
}

type resendRequest struct {
	Email string `json:"email" validate:"omitempty,email" example:"user@example.com"`
	Phone string `json:"phone" validate:"omitempty,e164"  example:"+79161234567"`
}

type verificationResponse struct {
	ResendAfter time.Time `json:"resend_after"`
	ExpiresAt   time.Time `json:"expires_at"`
}

func toVerificationResponse(s *VerificationStatus) verificationResponse {
	return verificationResponse{ResendAfter: s.ResendAfter, ExpiresAt: s.ExpiresAt}
}
