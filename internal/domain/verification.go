package domain

import (
	"time"
)

type VerificationCode struct {
	ID          string
	Destination string
	Code        string
	Attempts    int
	MaxAttempts int
	ExpiresAt   time.Time
	ResendAfter time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (v *VerificationCode) IsExpired() bool {
	return time.Now().After(v.ExpiresAt)
}

func (v *VerificationCode) IsBlocked() bool {
	return v.Attempts >= v.MaxAttempts
}
