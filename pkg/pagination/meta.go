package pagination

type Meta interface{ isMeta() }

type PageMeta struct {
	Mode       Mode  `json:"mode"`
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

func (PageMeta) isMeta() {}

type CursorMeta struct {
	Mode       Mode    `json:"mode"`
	PerPage    int     `json:"per_page"`
	NextCursor *string `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
}

func (CursorMeta) isMeta() {}

func NewPageMeta(p Params, total int64) PageMeta {
	totalPages := 0
	if p.Limit > 0 {
		totalPages = int((total + int64(p.Limit) - 1) / int64(p.Limit))
	}
	return PageMeta{
		Mode:       ModePage,
		Page:       p.Page,
		PerPage:    p.Limit,
		Total:      total,
		TotalPages: totalPages,
	}
}

func NewCursorMeta(p Params, nextCursor *string) CursorMeta {
	return CursorMeta{
		Mode:       ModeCursor,
		PerPage:    p.Limit,
		NextCursor: nextCursor,
		HasMore:    nextCursor != nil,
	}
}
