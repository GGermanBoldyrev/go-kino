package identity

import (
	"time"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

type LoginInput struct {
	Contact  domain.Contact
	Password string
}

type VerificationStatus struct {
	ResendAfter time.Time
	ExpiresAt   time.Time
}

type RegisterInput struct {
	Contact       domain.Contact
	Password      string
	DataPolicy    bool
	Notifications bool
}

type VerifyInput struct {
	Contact domain.Contact
	Code    string
}

type CreateUserInput struct {
	Email         string
	Phone         string
	PasswordHash  string
	DataPolicy    bool
	Notifications bool
}

type TokenPair struct {
	AccessToken      string
	RefreshToken     string
	RefreshExpiresAt time.Time
}

type ClientType string

const (
	ClientWeb    ClientType = "web"
	ClientNative ClientType = "native"
)

type RefreshSession struct {
	UserID     string
	TokenHash  []byte
	ClientType ClientType
	ExpiresAt  time.Time
}

type RotateResult struct {
	UserID string
	OK     bool
}

type OutboxMessage struct {
	ID      string
	Contact domain.Contact
	Code    string
}
