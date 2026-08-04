package token_test

import (
	"errors"
	"testing"
	"time"

	"github.com/GGermanBoldyrev/go-kino/pkg/token"
)

const testAccessSecret = "test-access-secret-0123456789abc"

func newManager(t *testing.T, accessTTL time.Duration) *token.Manager {
	t.Helper()

	m, err := token.NewManager(token.Config{AccessSecret: testAccessSecret, AccessTTL: accessTTL})
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	return m
}

func TestNewManager_Validation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		cfg     token.Config
		wantErr bool
	}{
		{name: "valid with TTL default", cfg: token.Config{AccessSecret: "a"}},
		{name: "missing access secret", cfg: token.Config{}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := token.NewManager(tt.cfg)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewManager err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestManager_AccessRoundTrip(t *testing.T) {
	t.Parallel()

	m := newManager(t, time.Minute)

	tok, err := m.NewAccessToken("user-123")
	if err != nil {
		t.Fatalf("NewAccessToken: %v", err)
	}
	claims, err := m.ParseAccessToken(tok)
	if err != nil {
		t.Fatalf("ParseAccessToken: %v", err)
	}
	if claims.UserID != "user-123" {
		t.Fatalf("UserID = %q, want user-123", claims.UserID)
	}
}

func TestManager_ParseAccessToken_Rejects(t *testing.T) {
	t.Parallel()

	m := newManager(t, time.Minute)
	expired := newManager(t, -time.Minute)
	otherSecret, err := token.NewManager(
		token.Config{AccessSecret: "another-access-secret-0123456789", AccessTTL: time.Minute},
	)
	if err != nil {
		t.Fatalf("NewManager (other secret): %v", err)
	}

	expiredTok, err := expired.NewAccessToken("user-123")
	if err != nil {
		t.Fatalf("issue expired: %v", err)
	}
	foreignTok, err := otherSecret.NewAccessToken("user-123")
	if err != nil {
		t.Fatalf("issue foreign: %v", err)
	}

	tests := []struct {
		name    string
		tok     string
		wantErr error
	}{
		{name: "garbage", tok: "not.a.jwt", wantErr: token.ErrInvalidToken},
		{name: "empty", tok: "", wantErr: token.ErrInvalidToken},
		{name: "signed with another secret", tok: foreignTok, wantErr: token.ErrInvalidToken},
		{name: "expired", tok: expiredTok, wantErr: token.ErrExpiredToken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := m.ParseAccessToken(tt.tok)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
