package domain_test

import (
	"testing"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

func TestNormalizeEmail(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{"lowercases and trims", "  Foo@Bar.COM ", "foo@bar.com"},
		{"already normalized", "already@lower.io", "already@lower.io"},
		{"strips tabs and newlines", "\tSpaced@X.Ru\n", "spaced@x.ru"},
		{"empty stays empty", "", ""},
		{"inner whitespace is kept", "a b@x.com", "a b@x.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := domain.NormalizeEmail(tt.in); got != tt.want {
				t.Errorf("NormalizeEmail(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
