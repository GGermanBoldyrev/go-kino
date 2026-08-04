package identity

import "github.com/GGermanBoldyrev/go-kino/pkg/respond"

type TokenEnvelope struct {
	Success bool          `json:"success" example:"true"`
	Data    tokenResponse `json:"data"`
}

type VerificationEnvelope struct {
	Success bool                 `json:"success" example:"true"`
	Data    verificationResponse `json:"data"`
}

type UserEnvelope struct {
	Success bool         `json:"success" example:"true"`
	Data    userResponse `json:"data"`
}

type MessageEnvelope struct {
	Success bool                `json:"success" example:"true"`
	Data    respond.MessageData `json:"data"`
}

type EmptyEnvelope struct {
	Success bool `json:"success" example:"true"`
	Data    any  `json:"data"`
}
