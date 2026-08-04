package respond

import "github.com/GGermanBoldyrev/go-kino/pkg/validator"

type successResponse struct {
	Success bool `json:"success"`
	Data    any  `json:"data"`
	Meta    any  `json:"meta,omitempty"`
}

type metaEnvelope struct {
	Pagination any `json:"pagination"`
}

type errorResponse struct {
	Success bool                       `json:"success"`
	Error   string                     `json:"error"`
	Code    string                     `json:"code,omitempty"`
	Details validator.ValidationErrors `json:"details,omitempty"`
}

type ErrorBody struct {
	Success bool                       `json:"success"           example:"false"`
	Error   string                     `json:"error"             example:"something went wrong"`
	Code    string                     `json:"code,omitempty"    example:"account_taken"`
	Details validator.ValidationErrors `json:"details,omitempty"`
}
