package randutil_test

import (
	"strings"
	"testing"

	"github.com/GGermanBoldyrev/go-kino/pkg/randutil"
)

func TestNewRandomCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		length int
	}{
		{name: "empty", length: 0},
		{name: "single digit", length: 1},
		{name: "otp length", length: 6},
		{name: "long", length: 64},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			code, err := randutil.NewRandomCode(tt.length)
			if err != nil {
				t.Fatalf("NewRandomCode(%d): %v", tt.length, err)
			}
			if len(code) != tt.length {
				t.Fatalf("len = %d, want %d", len(code), tt.length)
			}
			for _, r := range code {
				if !strings.ContainsRune("0123456789", r) {
					t.Fatalf("code %q contains a non-digit %q", code, r)
				}
			}
		})
	}
}

func TestNewToken(t *testing.T) {
	t.Parallel()

	const nBytes = 32
	tok, err := randutil.NewToken(nBytes)
	if err != nil {
		t.Fatalf("NewToken: %v", err)
	}
	if len(tok) != 43 {
		t.Errorf("len = %d, want 43 for 32 raw base64url bytes", len(tok))
	}
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	for _, r := range tok {
		if !strings.ContainsRune(alphabet, r) {
			t.Fatalf("token %q contains a non-url-safe rune %q", tok, r)
		}
	}

	other, err := randutil.NewToken(nBytes)
	if err != nil {
		t.Fatalf("NewToken: %v", err)
	}
	if tok == other {
		t.Error("two tokens are identical, want distinct random values")
	}
}
