package identity

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

func authCfg() AuthConfig { return AuthConfig{RefreshTTL: time.Hour, ReuseLeeway: 10 * time.Second} }

const testPassword = "secret123"

func seededUser(t *testing.T, verified bool) *domain.User {
	t.Helper()

	hash, err := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	u := &domain.User{ID: "u1", Email: "user@kino.dom", PasswordHash: string(hash)}
	if verified {
		u.VerifiedAt = nowPtr()
	}
	return u
}

func wantDomainKind(t *testing.T, err error, kind domain.Kind, code string) {
	t.Helper()

	var de *domain.Error
	if !errors.As(err, &de) {
		t.Fatalf("error = %v, want *domain.Error", err)
	}
	if de.Kind != kind {
		t.Errorf("Kind = %d, want %d", de.Kind, kind)
	}
	if code != "" && de.Code != code {
		t.Errorf("Code = %q, want %q", de.Code, code)
	}
}

func TestAuthService_Login(t *testing.T) {
	t.Parallel()

	tokens := newTokens(t)
	infra := errors.New("db down")

	t.Run("success creates a session and issues tokens", func(t *testing.T) {
		t.Parallel()

		store := newUserStore().seed(seededUser(t, true))
		sessions := &fakeRefreshRepo{}
		svc := NewAuthService(store, tokens, sessions, authCfg())

		pair, err := svc.Login(
			context.Background(),
			LoginInput{Contact: emailContact("  USER@kino.dom "), Password: "secret123"}, ClientWeb,
		)
		if err != nil {
			t.Fatalf("Login: %v", err)
		}
		if pair.AccessToken == "" || pair.RefreshToken == "" {
			t.Errorf("pair = %+v, want both tokens set", pair)
		}
		if len(sessions.created) != 1 {
			t.Fatalf("created %d sessions, want 1", len(sessions.created))
		}
		if s := sessions.created[0]; s.UserID != "u1" || s.ClientType != ClientWeb || len(s.TokenHash) == 0 {
			t.Errorf("session = %+v, want u1/web with a hash", s)
		}
	})

	t.Run("wrong password is unauthorized", func(t *testing.T) {
		t.Parallel()

		store := newUserStore().seed(seededUser(t, true))
		svc := NewAuthService(store, tokens, &fakeRefreshRepo{}, authCfg())

		_, err := svc.Login(context.Background(),
			LoginInput{Contact: emailContact("user@kino.dom"), Password: "nope"}, ClientWeb)
		if !errors.Is(err, domain.ErrUnauthorized) {
			t.Errorf("err = %v, want ErrUnauthorized", err)
		}
	})

	t.Run("missing account is unauthorized (dummy bcrypt path)", func(t *testing.T) {
		t.Parallel()

		svc := NewAuthService(newUserStore(), tokens, &fakeRefreshRepo{}, authCfg())

		_, err := svc.Login(context.Background(),
			LoginInput{Contact: emailContact("ghost@kino.dom"), Password: "whatever"}, ClientWeb)
		if !errors.Is(err, domain.ErrUnauthorized) {
			t.Errorf("err = %v, want ErrUnauthorized", err)
		}
	})

	t.Run("unverified account is forbidden", func(t *testing.T) {
		t.Parallel()

		store := newUserStore().seed(seededUser(t, false))
		svc := NewAuthService(store, tokens, &fakeRefreshRepo{}, authCfg())

		_, err := svc.Login(context.Background(),
			LoginInput{Contact: emailContact("user@kino.dom"), Password: "secret123"}, ClientNative)
		wantDomainKind(t, err, domain.KindForbidden, "account_not_verified")
	})

	t.Run("lookup infra error propagates", func(t *testing.T) {
		t.Parallel()

		store := newUserStore()
		store.lookupErr = infra
		svc := NewAuthService(store, tokens, &fakeRefreshRepo{}, authCfg())

		_, err := svc.Login(context.Background(),
			LoginInput{Contact: emailContact("user@kino.dom"), Password: "x"}, ClientWeb)
		if !errors.Is(err, infra) {
			t.Errorf("err = %v, want the infra error", err)
		}
	})

	t.Run("session store error propagates", func(t *testing.T) {
		t.Parallel()

		store := newUserStore().seed(seededUser(t, true))
		svc := NewAuthService(store, tokens, &fakeRefreshRepo{createErr: infra}, authCfg())

		_, err := svc.Login(context.Background(),
			LoginInput{Contact: emailContact("user@kino.dom"), Password: "secret123"}, ClientWeb)
		if !errors.Is(err, infra) {
			t.Errorf("err = %v, want the infra error", err)
		}
	})
}

func TestAuthService_Refresh(t *testing.T) {
	t.Parallel()

	tokens := newTokens(t)
	infra := errors.New("db down")

	t.Run("rotation success issues a fresh rotated pair", func(t *testing.T) {
		t.Parallel()

		store := newUserStore().seed(&domain.User{ID: "u1", Email: "user@kino.dom", VerifiedAt: nowPtr()})
		sessions := &fakeRefreshRepo{rotateUserID: "u1", rotateOK: true}
		svc := NewAuthService(store, tokens, sessions, authCfg())

		pair, err := svc.Refresh(context.Background(), "oldraw")
		if err != nil {
			t.Fatalf("Refresh: %v", err)
		}
		if pair.AccessToken == "" || pair.RefreshToken == "" {
			t.Errorf("pair = %+v, want both tokens set", pair)
		}
		if pair.RefreshToken == "oldraw" {
			t.Error("refresh token was not rotated")
		}
		if !bytes.Equal(sessions.gotOldHash, hashToken("oldraw")) {
			t.Error("Rotate did not receive the hash of the presented token")
		}
	})

	t.Run("invalid or reused token is unauthorized", func(t *testing.T) {
		t.Parallel()

		svc := NewAuthService(newUserStore(), tokens, &fakeRefreshRepo{rotateOK: false}, authCfg())

		_, err := svc.Refresh(context.Background(), "whatever")
		if !errors.Is(err, domain.ErrUnauthorized) {
			t.Errorf("err = %v, want ErrUnauthorized", err)
		}
	})

	t.Run("unknown user is unauthorized", func(t *testing.T) {
		t.Parallel()

		sessions := &fakeRefreshRepo{rotateUserID: "ghost", rotateOK: true}
		svc := NewAuthService(newUserStore(), tokens, sessions, authCfg())

		_, err := svc.Refresh(context.Background(), "raw")
		if !errors.Is(err, domain.ErrUnauthorized) {
			t.Errorf("err = %v, want ErrUnauthorized", err)
		}
	})

	t.Run("unverified user is forbidden", func(t *testing.T) {
		t.Parallel()

		store := newUserStore().seed(&domain.User{ID: "u1", Email: "user@kino.dom"})
		sessions := &fakeRefreshRepo{rotateUserID: "u1", rotateOK: true}
		svc := NewAuthService(store, tokens, sessions, authCfg())

		_, err := svc.Refresh(context.Background(), "raw")
		wantDomainKind(t, err, domain.KindForbidden, "account_not_verified")
	})

	t.Run("rotate infra error propagates", func(t *testing.T) {
		t.Parallel()

		svc := NewAuthService(newUserStore(), tokens, &fakeRefreshRepo{rotateErr: infra}, authCfg())

		_, err := svc.Refresh(context.Background(), "raw")
		if !errors.Is(err, infra) {
			t.Errorf("err = %v, want the infra error", err)
		}
	})
}

func TestAuthService_Logout(t *testing.T) {
	t.Parallel()

	tokens := newTokens(t)

	t.Run("revokes the presented token", func(t *testing.T) {
		t.Parallel()

		sessions := &fakeRefreshRepo{}
		svc := NewAuthService(newUserStore(), tokens, sessions, authCfg())

		if err := svc.Logout(context.Background(), "raw"); err != nil {
			t.Fatalf("Logout: %v", err)
		}
		if len(sessions.revoked) != 1 || !bytes.Equal(sessions.revoked[0], hashToken("raw")) {
			t.Errorf("revoked = %v, want one call with the token hash", sessions.revoked)
		}
	})

	t.Run("empty token is a no-op", func(t *testing.T) {
		t.Parallel()

		sessions := &fakeRefreshRepo{}
		svc := NewAuthService(newUserStore(), tokens, sessions, authCfg())

		if err := svc.Logout(context.Background(), ""); err != nil {
			t.Fatalf("Logout: %v", err)
		}
		if len(sessions.revoked) != 0 {
			t.Errorf("revoked = %v, want no revoke for an empty token", sessions.revoked)
		}
	})
}
