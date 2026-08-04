package identity

import (
	"context"
	"net/http"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
	"github.com/GGermanBoldyrev/go-kino/internal/middleware"
	"github.com/GGermanBoldyrev/go-kino/internal/transport/http/web"
	"github.com/GGermanBoldyrev/go-kino/pkg/respond"
)

type userService interface {
	GetByID(ctx context.Context, id string) (*domain.User, error)
}

type UserHandler struct {
	svc userService
}

func NewUserHandler(svc userService) *UserHandler {
	return &UserHandler{svc: svc}
}

// @Summary		Current user
// @Description	Returns the profile of the user identified by the access token.
// @Tags			identity
// @Produce		json
// @Security		BearerAuth
// @Success		200	{object}	UserEnvelope
// @Failure		401	{object}	respond.ErrorBody	"missing or invalid access token"
// @Router			/api/v1/users/me [get]
func (h *UserHandler) getMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r.Context())
	if !ok {
		web.Fail(w, r, domain.ErrUnauthorized)
		return
	}

	user, err := h.svc.GetByID(r.Context(), userID)
	if err != nil {
		web.Fail(w, r, err)
		return
	}

	respond.OK(w, toUserResponse(user))
}
