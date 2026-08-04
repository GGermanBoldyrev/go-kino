package respond

import (
	"encoding/json"
	"net/http"

	"github.com/rs/zerolog/log"

	"github.com/GGermanBoldyrev/go-kino/pkg/validator"
)

type MessageData struct {
	Message string `json:"message" example:"account verified successfully"`
}

func OK(w http.ResponseWriter, data any) {
	write(w, http.StatusOK, successResponse{Success: true, Data: data})
}

func Created(w http.ResponseWriter, data any) {
	write(w, http.StatusCreated, successResponse{Success: true, Data: data})
}

func Paginated(w http.ResponseWriter, data, pag any) {
	write(w, http.StatusOK, successResponse{
		Success: true,
		Data:    data,
		Meta:    metaEnvelope{Pagination: pag},
	})
}

func OKMessage(w http.ResponseWriter, message string) {
	write(w, http.StatusOK, successResponse{
		Success: true,
		Data:    MessageData{Message: message},
	})
}

func CreatedMessage(w http.ResponseWriter, message string) {
	write(w, http.StatusCreated, successResponse{
		Success: true,
		Data:    MessageData{Message: message},
	})
}

func Error(w http.ResponseWriter, status int, message, code string) {
	write(w, status, errorResponse{Success: false, Error: message, Code: code})
}

func Validation(w http.ResponseWriter, errs validator.ValidationErrors) {
	write(w, http.StatusUnprocessableEntity, errorResponse{
		Success: false,
		Error:   "validation failed",
		Details: errs,
	})
}

func write(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Error().Err(err).Msg("respond: failed to encode response body")
	}
}
