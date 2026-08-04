package identity

import (
	"context"
	"crypto/sha256"
	"errors"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
	"github.com/GGermanBoldyrev/go-kino/pkg/randutil"
	"github.com/GGermanBoldyrev/go-kino/pkg/token"
)

const refreshTokenBytes = 32

var dummyHash = sync.OnceValue(func() []byte {
	h, err := bcrypt.GenerateFromPassword([]byte("kinodom.timing.equalizer"), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	return h
})

type AuthConfig struct {
	RefreshTTL  time.Duration
	ReuseLeeway time.Duration
}

type AuthService struct {
	users    userReader
	tokens   *token.Manager
	sessions refreshSessionRepo
	cfg      AuthConfig
}

func NewAuthService(users userReader, tokens *token.Manager, sessions refreshSessionRepo, cfg AuthConfig) *AuthService {
	return &AuthService{users: users, tokens: tokens, sessions: sessions, cfg: cfg}
}

func (s *AuthService) Login(ctx context.Context, in LoginInput, ct ClientType) (*TokenPair, error) {
	user, err := s.users.GetByIdentifier(ctx, domain.NormalizeContact(in.Contact).Value)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyHash(), []byte(in.Password)) //nolint:errcheck // timing only
			return nil, domain.ErrUnauthorized
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)); err != nil {
		return nil, domain.ErrUnauthorized
	}

	if !user.IsVerified() {
		return nil, domain.Forbidden("account_not_verified", "account is not verified")
	}

	return s.startSession(ctx, user.ID, ct)
}

func (s *AuthService) Refresh(ctx context.Context, rawToken string) (*TokenPair, error) {
	newRaw, err := randutil.NewToken(refreshTokenBytes)
	if err != nil {
		return nil, err
	}
	expiresAt := time.Now().Add(s.cfg.RefreshTTL)

	res, err := s.sessions.Rotate(ctx, hashToken(rawToken), hashToken(newRaw), expiresAt, s.cfg.ReuseLeeway)
	if err != nil {
		return nil, err
	}
	if !res.OK {
		return nil, domain.ErrUnauthorized
	}

	user, err := s.users.GetByID(ctx, res.UserID)
	if err != nil {
		return nil, domain.ErrUnauthorized
	}
	if !user.IsVerified() {
		return nil, domain.Forbidden("account_not_verified", "account is not verified")
	}

	access, err := s.tokens.NewAccessToken(res.UserID)
	if err != nil {
		return nil, err
	}
	return &TokenPair{AccessToken: access, RefreshToken: newRaw, RefreshExpiresAt: expiresAt}, nil
}

func (s *AuthService) Logout(ctx context.Context, rawToken string) error {
	if rawToken == "" {
		return nil
	}
	return s.sessions.Revoke(ctx, hashToken(rawToken))
}

func (s *AuthService) startSession(ctx context.Context, userID string, ct ClientType) (*TokenPair, error) {
	access, err := s.tokens.NewAccessToken(userID)
	if err != nil {
		return nil, err
	}

	raw, err := randutil.NewToken(refreshTokenBytes)
	if err != nil {
		return nil, err
	}

	expiresAt := time.Now().Add(s.cfg.RefreshTTL)
	if err := s.sessions.Create(ctx, RefreshSession{
		UserID:     userID,
		TokenHash:  hashToken(raw),
		ClientType: ct,
		ExpiresAt:  expiresAt,
	}); err != nil {
		return nil, err
	}

	return &TokenPair{AccessToken: access, RefreshToken: raw, RefreshExpiresAt: expiresAt}, nil
}

func hashToken(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}
