package web

import (
	"encoding/json"
	"errors"
	"net/http"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog/log"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
	"github.com/GGermanBoldyrev/go-kino/pkg/pagination"
	"github.com/GGermanBoldyrev/go-kino/pkg/respond"
	"github.com/GGermanBoldyrev/go-kino/pkg/validator"
)

var statusByKind = map[domain.Kind]int{
	domain.KindInternal:     http.StatusInternalServerError,
	domain.KindBadRequest:   http.StatusBadRequest,
	domain.KindValidation:   http.StatusUnprocessableEntity,
	domain.KindUnauthorized: http.StatusUnauthorized,
	domain.KindForbidden:    http.StatusForbidden,
	domain.KindNotFound:     http.StatusNotFound,
	domain.KindConflict:     http.StatusConflict,
	domain.KindGone:         http.StatusGone,
	domain.KindRateLimited:  http.StatusTooManyRequests,
}

func Bind(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		Fail(w, r, domain.BadRequest("invalid request body"))
		return false
	}
	if err := validator.Validate(dst); err != nil {
		Fail(w, r, err)
		return false
	}
	return true
}

func Pagination(w http.ResponseWriter, r *http.Request, cfg pagination.Config) (pagination.Params, bool) {
	p, err := pagination.Parse(r.URL.Query(), cfg)
	if err != nil {
		Fail(w, r, err)
		return pagination.Params{}, false
	}
	return p, true
}

func Fail(w http.ResponseWriter, r *http.Request, err error) {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		respond.Validation(w, ve)
		return
	}

	var pe *pagination.ParseError
	if errors.As(err, &pe) {
		respond.Validation(w, validator.NewValidationError(pe.Param, pe.Message))
		return
	}

	var de *domain.Error
	if errors.As(err, &de) {
		failDomain(w, r, de)
		return
	}

	logInternal(r, err)
	respond.Error(w, http.StatusInternalServerError, "something went wrong", "")
}

func failDomain(w http.ResponseWriter, r *http.Request, de *domain.Error) {
	if de.Kind == domain.KindValidation {
		respond.Validation(w, validator.NewValidationError(de.Field, de.Message))
		return
	}

	status, ok := statusByKind[de.Kind]
	if !ok || de.Kind == domain.KindInternal {
		logInternal(r, de)
		respond.Error(w, http.StatusInternalServerError, "something went wrong", "")
		return
	}

	respond.Error(w, status, de.Message, de.Code)
}

func NotFound(w http.ResponseWriter, r *http.Request) {
	Fail(w, r, domain.ErrNotFound)
}

func MethodNotAllowed(w http.ResponseWriter, _ *http.Request) {
	respond.Error(w, http.StatusMethodNotAllowed, "method not allowed", "")
}

func logInternal(r *http.Request, err error) {
	log.Error().
		Str("request_id", chimiddleware.GetReqID(r.Context())).
		Err(err).
		Msg("request failed")
}
