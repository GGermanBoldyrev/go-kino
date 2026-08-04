package identity

import (
	"context"
	"net/http"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
	"github.com/GGermanBoldyrev/go-kino/internal/transport/http/web"
	"github.com/GGermanBoldyrev/go-kino/pkg/respond"
)

type registrationService interface {
	Register(ctx context.Context, in RegisterInput) (*VerificationStatus, error)
	VerifyCode(ctx context.Context, in VerifyInput) error
	ResendCode(ctx context.Context, c domain.Contact) (*VerificationStatus, error)
}

type RegistrationHandler struct {
	svc registrationService
}

func NewRegistrationHandler(svc registrationService) *RegistrationHandler {
	return &RegistrationHandler{svc: svc}
}

// @Summary		Register
// @Description	Start registration with email OR phone (exactly one), password + confirmation, and data-policy consent. Creates an unverified account, sends a verification code, and returns resend/expiry timing.
// @Tags			identity
// @Accept			json
// @Produce		json
// @Param			request	body		registerRequest	true	"Registration data"
// @Success		201		{object}	VerificationEnvelope
// @Failure		409		{object}	respond.ErrorBody	"email or phone already taken"
// @Failure		422		{object}	respond.ErrorBody	"validation failed"
// @Failure		429		{object}	respond.ErrorBody	"too many requests (rate limited)"
// @Router			/api/v1/registration [post]
func (h *RegistrationHandler) register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if !web.Bind(w, r, &req) {
		return
	}

	contact, err := contactFrom(req.Email, req.Phone)
	if err != nil {
		web.Fail(w, r, err)
		return
	}

	status, err := h.svc.Register(r.Context(), req.toInput(contact))
	if err != nil {
		web.Fail(w, r, err)
		return
	}

	respond.Created(w, toVerificationResponse(status))
}

// @Summary		Verify code
// @Description	Confirm the account with the 6-digit code sent to the chosen email/phone.
// @Tags			identity
// @Accept			json
// @Produce		json
// @Param			request	body		verifyRequest	true	"Contact + 6-digit code"
// @Success		200		{object}	MessageEnvelope	"account verified"
// @Failure		401		{object}	respond.ErrorBody	"invalid code"
// @Failure		410		{object}	respond.ErrorBody	"code expired"
// @Failure		422		{object}	respond.ErrorBody	"validation failed"
// @Router			/api/v1/registration/code/verify [post]
func (h *RegistrationHandler) verify(w http.ResponseWriter, r *http.Request) {
	var req verifyRequest
	if !web.Bind(w, r, &req) {
		return
	}

	contact, err := contactFrom(req.Email, req.Phone)
	if err != nil {
		web.Fail(w, r, err)
		return
	}

	if err := h.svc.VerifyCode(r.Context(), req.toInput(contact)); err != nil {
		web.Fail(w, r, err)
		return
	}

	respond.OKMessage(w, "account verified successfully")
}

// @Summary		Resend code
// @Description	Request a new verification code. Evasive by design: always returns the same timing whether or not the account exists or is already verified.
// @Tags			identity
// @Accept			json
// @Produce		json
// @Param			request	body		resendRequest	true	"Contact (email or phone)"
// @Success		200		{object}	VerificationEnvelope
// @Failure		422		{object}	respond.ErrorBody	"validation failed"
// @Router			/api/v1/registration/code/resend [post]
func (h *RegistrationHandler) resendCode(w http.ResponseWriter, r *http.Request) {
	var req resendRequest
	if !web.Bind(w, r, &req) {
		return
	}

	contact, err := contactFrom(req.Email, req.Phone)
	if err != nil {
		web.Fail(w, r, err)
		return
	}

	status, err := h.svc.ResendCode(r.Context(), contact)
	if err != nil {
		web.Fail(w, r, err)
		return
	}

	respond.OK(w, toVerificationResponse(status))
}
