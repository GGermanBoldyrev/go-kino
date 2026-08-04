package identity

import (
	"context"
	"errors"
	"testing"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

func TestUserService(t *testing.T) {
	t.Parallel()

	store := newUserStore().seed(&domain.User{ID: "u1", Email: "user@kino.dom"})
	svc := NewUserService(store)

	t.Run("GetByID delegates", func(t *testing.T) {
		t.Parallel()

		u, err := svc.GetByID(context.Background(), "u1")
		if err != nil || u.ID != "u1" {
			t.Fatalf("GetByID = %v, %v; want user u1", u, err)
		}

		if _, err := svc.GetByID(context.Background(), "ghost"); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("GetByID(ghost) err = %v, want ErrNotFound", err)
		}
	})
}
