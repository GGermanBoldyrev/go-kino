package domain_test

import (
	"testing"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

func TestNormalizePhone(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name, in, want string
	}{
		{"keeps leading plus and digits", "+7 (999) 123-45-67", "+79991234567"},
		{"drops a non-leading plus", "8+800", "8800"},
		{"trims surrounding space", "  +155501  ", "+155501"},
		{"empty stays empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := domain.NormalizePhone(tt.in); got != tt.want {
				t.Errorf("NormalizePhone(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestNormalizeContact(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   domain.Contact
		want domain.Contact
	}{
		{
			"email is lowercased and trimmed",
			domain.Contact{Channel: domain.ChannelEmail, Value: "  Foo@Bar.COM "},
			domain.Contact{Channel: domain.ChannelEmail, Value: "foo@bar.com"},
		},
		{
			"phone is stripped",
			domain.Contact{Channel: domain.ChannelPhone, Value: "+7 999 111"},
			domain.Contact{Channel: domain.ChannelPhone, Value: "+7999111"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := domain.NormalizeContact(tt.in); got != tt.want {
				t.Errorf("NormalizeContact(%+v) = %+v, want %+v", tt.in, got, tt.want)
			}
		})
	}
}
