package pagination_test

import (
	"errors"
	"net/url"
	"reflect"
	"testing"

	"github.com/GGermanBoldyrev/go-kino/pkg/pagination"
)

func query(t *testing.T, raw string) url.Values {
	t.Helper()

	q, err := url.ParseQuery(raw)
	if err != nil {
		t.Fatalf("ParseQuery(%q): %v", raw, err)
	}
	return q
}

func TestParse(t *testing.T) {
	t.Parallel()

	rich := pagination.Config{
		DefaultLimit: 10,
		MaxLimit:     50,
		DefaultSort:  "created_at",
		DefaultOrder: pagination.OrderDesc,
		AllowedSorts: []string{"name", "created_at"},
	}

	tests := []struct {
		name string
		raw  string
		cfg  pagination.Config
		want pagination.Params
	}{
		{
			"defaults from zero config",
			"",
			pagination.Config{},
			pagination.Params{Mode: pagination.ModePage, Limit: 20, Page: 1, Order: pagination.OrderDesc},
		},
		{
			"cursor mode",
			"mode=cursor&cursor=abc",
			pagination.Config{},
			pagination.Params{Mode: pagination.ModeCursor, Limit: 20, Cursor: "abc", Order: pagination.OrderDesc},
		},
		{
			"unknown mode falls back to page",
			"mode=weird",
			pagination.Config{},
			pagination.Params{Mode: pagination.ModePage, Limit: 20, Page: 1, Order: pagination.OrderDesc},
		},
		{
			"custom limit",
			"limit=5",
			pagination.Config{},
			pagination.Params{Mode: pagination.ModePage, Limit: 5, Page: 1, Order: pagination.OrderDesc},
		},
		{
			"page offset computed",
			"page=3&limit=10",
			pagination.Config{},
			pagination.Params{Mode: pagination.ModePage, Limit: 10, Page: 3, Offset: 20, Order: pagination.OrderDesc},
		},
		{
			"default sort applied",
			"",
			rich,
			pagination.Params{
				Mode: pagination.ModePage, Limit: 10, Page: 1,
				Sort: "created_at", Order: pagination.OrderDesc,
			},
		},
		{
			"whitelisted sort and asc order",
			"sort=name&order=asc",
			rich,
			pagination.Params{
				Mode: pagination.ModePage, Limit: 10, Page: 1,
				Sort: "name", Order: pagination.OrderAsc,
			},
		},
		{
			"custom max limit boundary",
			"limit=50",
			rich,
			pagination.Params{
				Mode: pagination.ModePage, Limit: 50, Page: 1,
				Sort: "created_at", Order: pagination.OrderDesc,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := pagination.Parse(query(t, tt.raw), tt.cfg)
			if err != nil {
				t.Fatalf("Parse: unexpected error %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Parse() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParse_Rejections(t *testing.T) {
	t.Parallel()

	rich := pagination.Config{MaxLimit: 50, AllowedSorts: []string{"name"}}

	tests := []struct {
		name      string
		raw       string
		cfg       pagination.Config
		wantParam string
	}{
		{"limit zero", "limit=0", pagination.Config{}, "limit"},
		{"limit non-numeric", "limit=abc", pagination.Config{}, "limit"},
		{"limit over default max", "limit=1000", pagination.Config{}, "limit"},
		{"limit over custom max", "limit=51", rich, "limit"},
		{"page zero", "page=0", pagination.Config{}, "page"},
		{"page non-numeric", "page=x", pagination.Config{}, "page"},
		{"sort not in whitelist", "sort=evil", rich, "sort"},
		{"sort rejected when whitelist empty", "sort=name", pagination.Config{}, "sort"},
		{"order invalid", "order=sideways", pagination.Config{}, "order"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := pagination.Parse(query(t, tt.raw), tt.cfg)
			var pe *pagination.ParseError
			if !errors.As(err, &pe) {
				t.Fatalf("Parse() error = %v, want *ParseError", err)
			}
			if pe.Param != tt.wantParam {
				t.Errorf("ParseError.Param = %q, want %q", pe.Param, tt.wantParam)
			}
			if pe.Error() != pe.Message {
				t.Errorf("Error() = %q, want it to equal Message %q", pe.Error(), pe.Message)
			}
		})
	}
}
