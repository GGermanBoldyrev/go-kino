package pagination_test

import (
	"errors"
	"testing"

	"github.com/GGermanBoldyrev/go-kino/pkg/pagination"
)

func TestEncodeDecodeCursor_RoundTrip(t *testing.T) {
	t.Parallel()

	payloads := []string{"", "id-42", "2026-07-15T00:00:00Z|018f...", "юникод|Ω"}

	for _, payload := range payloads {
		token := pagination.EncodeCursor(payload)
		got, err := pagination.DecodeCursor(token)
		if err != nil {
			t.Fatalf("DecodeCursor(%q): %v", token, err)
		}
		if got != payload {
			t.Errorf("round trip = %q, want %q", got, payload)
		}
	}
}

func TestDecodeCursor_Malformed(t *testing.T) {
	t.Parallel()

	_, err := pagination.DecodeCursor("!!! not base64 !!!")
	var pe *pagination.ParseError
	if !errors.As(err, &pe) {
		t.Fatalf("DecodeCursor error = %v, want *ParseError", err)
	}
	if pe.Param != "cursor" {
		t.Errorf("ParseError.Param = %q, want cursor", pe.Param)
	}
}
