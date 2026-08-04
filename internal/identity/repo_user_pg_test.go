package identity

import (
	"context"
	"errors"
	"testing"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

func TestUserRepo_Integration(t *testing.T) {
	pool := livePool(t)
	repo := NewUserRepo(pool)
	ctx := context.Background()

	email := uniqueEmail("user")
	phone := "+1999" + email[5:15]
	t.Cleanup(func() {
		if _, e := pool.Exec(ctx, "DELETE FROM users WHERE email = $1 OR phone = $2", email, phone); e != nil {
			t.Logf("cleanup users: %v", e)
		}
	})

	_, err := repo.GetByIdentifier(ctx, email)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("GetByIdentifier before create = %v, want ErrNotFound", err)
	}

	created, err := repo.Create(
		ctx,
		CreateUserInput{Email: email, PasswordHash: "hash", DataPolicy: true, Notifications: true},
	)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID == "" || created.Email != email || created.Phone != "" || created.IsVerified() ||
		created.DataPolicyAcceptedAt == nil {
		t.Fatalf("created = %+v, want a fresh unverified email user with no phone", created)
	}
	if created.NotificationsOptInAt == nil {
		t.Error("NotificationsOptInAt is nil, want a timestamp for an opted-in user")
	}
	if created.CreatedAt.IsZero() {
		t.Error("CreatedAt not populated by RETURNING")
	}

	byEmail, err := repo.GetByIdentifier(ctx, email)
	if err != nil || byEmail.ID != created.ID {
		t.Fatalf("GetByIdentifier(email) = %+v, %v; want the created user", byEmail, err)
	}
	byID, err := repo.GetByID(ctx, created.ID)
	if err != nil || byID.Email != email {
		t.Fatalf("GetByID = %+v, %v; want the created user", byID, err)
	}

	_, err = repo.GetByID(ctx, "00000000-0000-0000-0000-000000000000")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("GetByID(absent) = %v, want ErrNotFound", err)
	}

	if err = repo.SetVerified(ctx, email); err != nil {
		t.Fatalf("SetVerified: %v", err)
	}
	verified, err := repo.GetByIdentifier(ctx, email)
	if err != nil || !verified.IsVerified() {
		t.Errorf("after SetVerified = %+v, %v; want is_verified true", verified, err)
	}

	phoneUser, err := repo.Create(ctx, CreateUserInput{Phone: phone, PasswordHash: "hash", DataPolicy: true})
	if err != nil {
		t.Fatalf("Create(phone): %v", err)
	}
	if phoneUser.Phone != phone || phoneUser.Email != "" || phoneUser.NotificationsOptInAt != nil {
		t.Errorf("phone user = %+v, want phone set, email empty, no notifications", phoneUser)
	}
	byPhone, err := repo.GetByIdentifier(ctx, phone)
	if err != nil || byPhone.ID != phoneUser.ID {
		t.Errorf("GetByIdentifier(phone) = %+v, %v; want the phone user", byPhone, err)
	}
}
