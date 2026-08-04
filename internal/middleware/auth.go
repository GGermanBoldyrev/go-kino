package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/GGermanBoldyrev/go-kino/internal/audit"
	"github.com/GGermanBoldyrev/go-kino/internal/domain"
	"github.com/GGermanBoldyrev/go-kino/internal/transport/http/web"
	"github.com/GGermanBoldyrev/go-kino/pkg/token"
)

type contextKey string

const userIDKey contextKey = "userID"

func Auth(tokens *token.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw := r.Header.Get("Authorization")
			if raw == "" || !strings.HasPrefix(raw, "Bearer ") {
				web.Fail(w, r, domain.ErrUnauthorized)
				return
			}

			claims, err := tokens.ParseAccessToken(strings.TrimPrefix(raw, "Bearer "))
			if err != nil {
				web.Fail(w, r, domain.ErrUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, claims.UserID)
			ctx = audit.WithActor(ctx, claims.UserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserIDFromCtx(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(userIDKey).(string)
	return id, ok
}
