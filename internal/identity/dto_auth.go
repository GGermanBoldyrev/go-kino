package identity

import (
	"time"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

type loginRequest struct {
	Email    string `json:"email"    validate:"omitempty,email" example:"user@example.com"`
	Phone    string `json:"phone"    validate:"omitempty,e164"  example:"+79161234567"`
	Password string `json:"password" validate:"required"        example:"s3cret-passw0rd"`
}

func (r loginRequest) toInput(c domain.Contact) LoginInput {
	return LoginInput{Contact: c, Password: r.Password}
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required" example:"kQ7c...opaque"`
}

type tokenResponse struct {
	AccessToken      string     `json:"access_token"                 example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	RefreshToken     string     `json:"refresh_token,omitempty"      example:"kQ7c...opaque"`
	RefreshExpiresAt *time.Time `json:"refresh_expires_at,omitempty"`
}

func toTokenResponse(pair *TokenPair, ct ClientType) tokenResponse {
	resp := tokenResponse{AccessToken: pair.AccessToken}
	if ct == ClientNative {
		resp.RefreshToken = pair.RefreshToken
		resp.RefreshExpiresAt = &pair.RefreshExpiresAt
	}
	return resp
}
