package token

import (
	"cmp"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Config struct {
	AccessSecret string
	AccessTTL    time.Duration
}

const defaultAccessTTL = 15 * time.Minute

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token has expired")
)

const typeAccess = "access"

type Claims struct {
	jwt.RegisteredClaims

	UserID    string `json:"user_id"`
	TokenType string `json:"token_type"`
}

type Manager struct {
	accessSecret []byte
	accessTTL    time.Duration
}

func NewManager(cfg Config) (*Manager, error) {
	if cfg.AccessSecret == "" {
		return nil, errors.New("token: access secret is required")
	}

	return &Manager{
		accessSecret: []byte(cfg.AccessSecret),
		accessTTL:    cmp.Or(cfg.AccessTTL, defaultAccessTTL),
	}, nil
}

func (m *Manager) NewAccessToken(userID string) (string, error) {
	return m.newToken(userID, typeAccess, m.accessSecret, m.accessTTL)
}

func (m *Manager) ParseAccessToken(tokenStr string) (*Claims, error) {
	return m.parseToken(tokenStr, typeAccess, m.accessSecret)
}

func (m *Manager) newToken(userID, typ string, secret []byte, ttl time.Duration) (string, error) {
	claims := Claims{
		UserID:    userID,
		TokenType: typ,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

func (m *Manager) parseToken(tokenStr, typ string, secret []byte) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid || claims.TokenType != typ {
		return nil, ErrInvalidToken
	}

	return claims, nil
}
