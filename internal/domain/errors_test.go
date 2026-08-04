package domain_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

func TestErrorMessage(t *testing.T) {
	t.Parallel()

	e := domain.Conflict("email_taken", "email is already registered")
	if got := e.Error(); got != "email is already registered" {
		t.Errorf("Error() = %q, want the message", got)
	}
}

func TestConstructors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		err       *domain.Error
		wantKind  domain.Kind
		wantCode  string
		wantMsg   string
		wantField string
	}{
		{"BadRequest", domain.BadRequest("bad body"), domain.KindBadRequest, "", "bad body", ""},
		{"Invalid", domain.Invalid("code", "invalid code"), domain.KindValidation, "", "invalid code", "code"},
		{"Forbidden", domain.Forbidden("not_verified", "nope"), domain.KindForbidden, "not_verified", "nope", ""},
		{"Conflict", domain.Conflict("dup", "exists"), domain.KindConflict, "dup", "exists", ""},
		{"Gone", domain.Gone("expired", "gone"), domain.KindGone, "expired", "gone", ""},
		{"RateLimited", domain.RateLimited("cooldown", "slow"), domain.KindRateLimited, "cooldown", "slow", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if tt.err.Kind != tt.wantKind {
				t.Errorf("Kind = %d, want %d", tt.err.Kind, tt.wantKind)
			}
			if tt.err.Code != tt.wantCode {
				t.Errorf("Code = %q, want %q", tt.err.Code, tt.wantCode)
			}
			if tt.err.Message != tt.wantMsg {
				t.Errorf("Message = %q, want %q", tt.err.Message, tt.wantMsg)
			}
			if tt.err.Field != tt.wantField {
				t.Errorf("Field = %q, want %q", tt.err.Field, tt.wantField)
			}
		})
	}
}

func TestSentinels(t *testing.T) {
	t.Parallel()

	if domain.ErrNotFound.Kind != domain.KindNotFound {
		t.Errorf("ErrNotFound.Kind = %d, want KindNotFound", domain.ErrNotFound.Kind)
	}
	if domain.ErrUnauthorized.Kind != domain.KindUnauthorized {
		t.Errorf("ErrUnauthorized.Kind = %d, want KindUnauthorized", domain.ErrUnauthorized.Kind)
	}
}

func TestIs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		err    error
		target error
		want   bool
	}{
		{"same kind, different instance", domain.Conflict("a", "b"), domain.Conflict("c", "d"), true},
		{"sentinel matches any of its kind", &domain.Error{Kind: domain.KindNotFound}, domain.ErrNotFound, true},
		{"wrapped still matches", fmt.Errorf("ctx: %w", domain.ErrNotFound), domain.ErrNotFound, true},
		{"different kind", domain.Conflict("a", "b"), domain.ErrNotFound, false},
		{"non-domain target", domain.ErrNotFound, errors.New("plain"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := errors.Is(tt.err, tt.target); got != tt.want {
				t.Errorf("errors.Is = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAs(t *testing.T) {
	t.Parallel()

	wrapped := fmt.Errorf("layer: %w", domain.Conflict("email_taken", "exists"))

	var de *domain.Error
	if !errors.As(wrapped, &de) {
		t.Fatal("errors.As did not extract *domain.Error")
	}
	if de.Code != "email_taken" {
		t.Errorf("Code = %q, want email_taken", de.Code)
	}
}
