package domain

import (
	"strings"
	"time"
)

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

type User struct {
	ID                   string
	Email                string
	Phone                string
	PasswordHash         string
	VerifiedAt           *time.Time
	DataPolicyAcceptedAt *time.Time
	NotificationsOptInAt *time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

func (u User) IsVerified() bool { return u.VerifiedAt != nil }
