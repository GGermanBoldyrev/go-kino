package domain_test

import (
	"testing"
	"time"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

func TestVerificationCode_IsExpired(t *testing.T) {
	t.Parallel()

	now := time.Now()

	tests := []struct {
		name      string
		expiresAt time.Time
		want      bool
	}{
		{"future expiry is not expired", now.Add(time.Minute), false},
		{"past expiry is expired", now.Add(-time.Minute), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			vc := domain.VerificationCode{ExpiresAt: tt.expiresAt}
			if got := vc.IsExpired(); got != tt.want {
				t.Errorf("IsExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVerificationCode_IsBlocked(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		attempts    int
		maxAttempts int
		want        bool
	}{
		{"below limit", 2, 5, false},
		{"at limit", 5, 5, true},
		{"above limit", 6, 5, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			vc := domain.VerificationCode{Attempts: tt.attempts, MaxAttempts: tt.maxAttempts}
			if got := vc.IsBlocked(); got != tt.want {
				t.Errorf("IsBlocked() = %v, want %v", got, tt.want)
			}
		})
	}
}
