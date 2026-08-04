package pagination

import (
	"cmp"
	"fmt"
	"net/url"
	"slices"
	"strconv"
)

type Mode string

const (
	ModePage   Mode = "page"
	ModeCursor Mode = "cursor"
)

type Order string

const (
	OrderAsc  Order = "asc"
	OrderDesc Order = "desc"
)

const (
	fallbackDefaultLimit = 20
	fallbackMaxLimit     = 100
)

type Config struct {
	DefaultLimit int
	MaxLimit     int
	DefaultSort  string
	DefaultOrder Order
	AllowedSorts []string
}

func (c Config) withDefaults() Config {
	c.DefaultLimit = cmp.Or(c.DefaultLimit, fallbackDefaultLimit)
	c.MaxLimit = cmp.Or(c.MaxLimit, fallbackMaxLimit)
	c.DefaultOrder = Order(cmp.Or(string(c.DefaultOrder), string(OrderDesc)))
	return c
}

type Params struct {
	Mode   Mode
	Limit  int
	Offset int
	Page   int
	Cursor string
	Sort   string
	Order  Order
}

type ParseError struct {
	Param   string
	Message string
}

func (e *ParseError) Error() string { return e.Message }

func Parse(q url.Values, cfg Config) (Params, error) {
	cfg = cfg.withDefaults()

	mode := Mode(q.Get("mode"))
	if mode != ModeCursor {
		mode = ModePage
	}

	limit, err := parseLimit(q.Get("limit"), cfg)
	if err != nil {
		return Params{}, err
	}

	sort, order, err := parseSort(q, cfg)
	if err != nil {
		return Params{}, err
	}

	p := Params{Mode: mode, Limit: limit, Sort: sort, Order: order}

	switch mode {
	case ModeCursor:
		p.Cursor = q.Get("cursor")
	case ModePage:
		page, err := parsePage(q.Get("page"))
		if err != nil {
			return Params{}, err
		}
		p.Page = page
		p.Offset = (page - 1) * limit
	}

	return p, nil
}

func parseLimit(raw string, cfg Config) (int, error) {
	if raw == "" {
		return cfg.DefaultLimit, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, &ParseError{Param: "limit", Message: "limit must be a positive integer"}
	}
	if n > cfg.MaxLimit {
		return 0, &ParseError{Param: "limit", Message: fmt.Sprintf("limit must not exceed %d", cfg.MaxLimit)}
	}
	return n, nil
}

func parsePage(raw string) (int, error) {
	if raw == "" {
		return 1, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, &ParseError{Param: "page", Message: "page must be a positive integer"}
	}
	return n, nil
}

func parseSort(q url.Values, cfg Config) (string, Order, error) {
	sort := cfg.DefaultSort
	if raw := q.Get("sort"); raw != "" {
		if !slices.Contains(cfg.AllowedSorts, raw) {
			return "", "", &ParseError{Param: "sort", Message: "unknown sort field"}
		}
		sort = raw
	}

	order := cfg.DefaultOrder
	if raw := q.Get("order"); raw != "" {
		switch Order(raw) {
		case OrderAsc, OrderDesc:
			order = Order(raw)
		default:
			return "", "", &ParseError{Param: "order", Message: "order must be asc or desc"}
		}
	}

	return sort, order, nil
}
