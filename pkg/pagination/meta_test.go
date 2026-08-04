package pagination_test

import (
	"testing"

	"github.com/GGermanBoldyrev/go-kino/pkg/pagination"
)

var (
	_ pagination.Meta = pagination.PageMeta{}
	_ pagination.Meta = pagination.CursorMeta{}
)

func TestNewPageMeta(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		limit          int
		total          int64
		wantTotalPages int
	}{
		{"empty result", 10, 0, 0},
		{"exact multiple", 10, 20, 2},
		{"ceil remainder", 10, 25, 3},
		{"zero limit guarded", 0, 5, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			p := pagination.Params{Page: 2, Limit: tt.limit}
			got := pagination.NewPageMeta(p, tt.total)

			if got.Mode != pagination.ModePage {
				t.Errorf("Mode = %q, want page", got.Mode)
			}
			if got.Page != 2 || got.PerPage != tt.limit || got.Total != tt.total {
				t.Errorf("meta = %+v, want page=2 per_page=%d total=%d", got, tt.limit, tt.total)
			}
			if got.TotalPages != tt.wantTotalPages {
				t.Errorf("TotalPages = %d, want %d", got.TotalPages, tt.wantTotalPages)
			}
		})
	}
}

func TestNewCursorMeta(t *testing.T) {
	t.Parallel()

	p := pagination.Params{Limit: 15}

	last := pagination.NewCursorMeta(p, nil)
	if last.Mode != pagination.ModeCursor || last.PerPage != 15 {
		t.Errorf("meta = %+v, want cursor mode per_page=15", last)
	}
	if last.HasMore || last.NextCursor != nil {
		t.Errorf("last page = %+v, want has_more=false next_cursor=nil", last)
	}

	next := "tok"
	more := pagination.NewCursorMeta(p, &next)
	if !more.HasMore || more.NextCursor == nil || *more.NextCursor != "tok" {
		t.Errorf("more = %+v, want has_more=true next_cursor=tok", more)
	}
}
