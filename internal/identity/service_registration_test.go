package identity

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/GGermanBoldyrev/go-kino/internal/audit"
	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

func TestRegistrationService_AuditsUserCreated(t *testing.T) {
	t.Parallel()

	newInput := func(email string) RegisterInput {
		return RegisterInput{Contact: emailContact(email), Password: "secret123", DataPolicy: true}
	}

	t.Run("new user is audited as created, without the password", func(t *testing.T) {
		t.Parallel()

		rec := &fakeRecorder{}
		svc := newRegSvcRec(newUserStore(), &fakeVerificationRepo{upsertOK: true}, &fakeOutbox{}, rec)

		if _, err := svc.Register(context.Background(), newInput("new@kino.dom")); err != nil {
			t.Fatalf("Register: %v", err)
		}
		if len(rec.entries) != 1 {
			t.Fatalf("audit entries = %d, want 1", len(rec.entries))
		}
		e := rec.entries[0]
		if e.Entity != "user" || e.Event != audit.EventCreated || e.EntityID == "" {
			t.Errorf("entry = %+v, want entity=user event=created with an id", e)
		}
		for _, ch := range e.Changes {
			if ch.Field == "password" || ch.Field == "password_hash" {
				t.Errorf("audit leaked a password field: %+v", ch)
			}
		}
	})

	t.Run("audit failure does not fail registration (best-effort)", func(t *testing.T) {
		t.Parallel()

		rec := &fakeRecorder{err: errors.New("audit db down")}
		svc := newRegSvcRec(newUserStore(), &fakeVerificationRepo{upsertOK: true}, &fakeOutbox{}, rec)

		if _, err := svc.Register(context.Background(), newInput("new2@kino.dom")); err != nil {
			t.Errorf("Register = %v, want nil despite the audit error", err)
		}
	})

	t.Run("resend to an existing user records nothing", func(t *testing.T) {
		t.Parallel()

		store := newUserStore().seed(&domain.User{ID: "u1", Email: "user@kino.dom"})
		rec := &fakeRecorder{}
		svc := newRegSvcRec(store, &fakeVerificationRepo{upsertOK: true}, &fakeOutbox{}, rec)

		if _, err := svc.Register(context.Background(),
			RegisterInput{Contact: emailContact("user@kino.dom"), Password: "x"}); err != nil {
			t.Fatalf("Register: %v", err)
		}
		if len(rec.entries) != 0 {
			t.Errorf("audit entries = %d, want 0 (no user created on resend)", len(rec.entries))
		}
	})
}

func newRegSvc(store *fakeUserStore, ver *fakeVerificationRepo, outbox *fakeOutbox) *RegistrationService {
	return newRegSvcRec(store, ver, outbox, &fakeRecorder{})
}

func newRegSvcRec(
	store *fakeUserStore, ver *fakeVerificationRepo, outbox *fakeOutbox, rec *fakeRecorder,
) *RegistrationService {
	return NewRegistrationService(store, store, ver, outbox, rec, RegistrationConfig{
		CodeTTL:        15 * time.Minute,
		ResendCooldown: time.Minute,
	})
}

func validCode() *domain.VerificationCode {
	return &domain.VerificationCode{
		ID: "c1", Destination: "user@kino.dom", Code: "123456",
		Attempts: 0, MaxAttempts: 5,
		ExpiresAt:   time.Now().Add(time.Hour),
		ResendAfter: time.Now().Add(-time.Hour),
	}
}

func TestRegistrationService_Register(t *testing.T) {
	t.Parallel()

	infra := errors.New("db down")

	t.Run("new account is created and a code is sent", func(t *testing.T) {
		t.Parallel()

		store, ver, outbox := newUserStore(), &fakeVerificationRepo{upsertOK: true}, &fakeOutbox{}
		svc := newRegSvc(store, ver, outbox)

		status, err := svc.Register(
			context.Background(),
			RegisterInput{Contact: emailContact("NEW@kino.dom"), Password: "secret123", DataPolicy: true},
		)
		if err != nil {
			t.Fatalf("Register: %v", err)
		}
		if status == nil || !status.ResendAfter.After(time.Now()) || !status.ExpiresAt.After(status.ResendAfter) {
			t.Errorf("status = %+v, want resend_after in the future and expires_at after it", status)
		}
		if len(store.created) != 1 || store.created[0].Email != "new@kino.dom" {
			t.Errorf("created = %+v, want one normalized user", store.created)
		}
		if store.created[0].PasswordHash == "secret123" || store.created[0].PasswordHash == "" {
			t.Error("password must be hashed, not stored raw or empty")
		}
		if outbox.calls != 1 || outbox.enqueuedTo != "new@kino.dom" || len(outbox.enqueuedCode) != codeLen {
			t.Errorf("outbox = %+v, want one 6-digit code to the normalized email", outbox)
		}
	})

	t.Run("phone registration creates a phone user and sends over SMS", func(t *testing.T) {
		t.Parallel()

		store, ver, outbox := newUserStore(), &fakeVerificationRepo{upsertOK: true}, &fakeOutbox{}
		svc := newRegSvc(store, ver, outbox)

		_, err := svc.Register(context.Background(), RegisterInput{
			Contact: phoneContact("+7 999 111"), Password: "secret123", DataPolicy: true, Notifications: true,
		})
		if err != nil {
			t.Fatalf("Register: %v", err)
		}
		if len(store.created) != 1 || store.created[0].Phone != "+7999111" ||
			store.created[0].Email != "" || !store.created[0].Notifications {
			t.Errorf("created = %+v, want a normalized phone user opted in to notifications", store.created)
		}
		if outbox.enqueuedChannel != domain.ChannelPhone || outbox.enqueuedTo != "+7999111" {
			t.Errorf("outbox = %+v, want an SMS-channel send to the normalized phone", outbox)
		}
	})

	t.Run("existing unverified account resends without recreating", func(t *testing.T) {
		t.Parallel()

		store := newUserStore().seed(&domain.User{ID: "u1", Email: "user@kino.dom"})
		ver, outbox := &fakeVerificationRepo{upsertOK: true}, &fakeOutbox{}
		svc := newRegSvc(store, ver, outbox)

		if _, err := svc.Register(
			context.Background(),
			RegisterInput{Contact: emailContact("user@kino.dom"), Password: "x"},
		); err != nil {
			t.Fatalf("Register: %v", err)
		}
		if len(store.created) != 0 {
			t.Errorf("created = %+v, want none for an existing account", store.created)
		}
		if outbox.calls != 1 {
			t.Errorf("outbox.calls = %d, want 1", outbox.calls)
		}
	})

	t.Run("verified account conflicts", func(t *testing.T) {
		t.Parallel()

		store := newUserStore().seed(&domain.User{ID: "u1", Email: "user@kino.dom", VerifiedAt: nowPtr()})
		ver, outbox := &fakeVerificationRepo{}, &fakeOutbox{}
		svc := newRegSvc(store, ver, outbox)

		_, err := svc.Register(
			context.Background(),
			RegisterInput{Contact: emailContact("user@kino.dom"), Password: "x"},
		)
		wantDomainKind(t, err, domain.KindConflict, "account_taken")
		if outbox.calls != 0 {
			t.Errorf("outbox.calls = %d, want 0", outbox.calls)
		}
	})

	t.Run("lookup infra error propagates", func(t *testing.T) {
		t.Parallel()

		store := newUserStore()
		store.lookupErr = infra
		svc := newRegSvc(store, &fakeVerificationRepo{}, &fakeOutbox{})

		_, err := svc.Register(
			context.Background(),
			RegisterInput{Contact: emailContact("user@kino.dom"), Password: "x"},
		)
		if !errors.Is(err, infra) {
			t.Errorf("err = %v, want the infra error", err)
		}
	})

	t.Run("create error propagates", func(t *testing.T) {
		t.Parallel()

		store := newUserStore()
		store.createErr = infra
		svc := newRegSvc(store, &fakeVerificationRepo{}, &fakeOutbox{})

		_, err := svc.Register(
			context.Background(),
			RegisterInput{Contact: emailContact("new@kino.dom"), Password: "x"},
		)
		if !errors.Is(err, infra) {
			t.Errorf("err = %v, want the infra error", err)
		}
	})

	t.Run("resend cooldown surfaces as rate limited", func(t *testing.T) {
		t.Parallel()

		store := newUserStore().seed(&domain.User{ID: "u1", Email: "user@kino.dom"})
		ver, outbox := &fakeVerificationRepo{upsertOK: false}, &fakeOutbox{}
		svc := newRegSvc(store, ver, outbox)

		_, err := svc.Register(
			context.Background(),
			RegisterInput{Contact: emailContact("user@kino.dom"), Password: "x"},
		)
		wantDomainKind(t, err, domain.KindRateLimited, "resend_cooldown")
		if outbox.calls != 0 {
			t.Errorf("outbox.calls = %d, want 0 when cooldown blocks the upsert", outbox.calls)
		}
	})

	t.Run("upsert infra error propagates", func(t *testing.T) {
		t.Parallel()

		store := newUserStore().seed(&domain.User{ID: "u1", Email: "user@kino.dom"})
		ver := &fakeVerificationRepo{upsertErr: infra}
		svc := newRegSvc(store, ver, &fakeOutbox{})

		_, err := svc.Register(
			context.Background(),
			RegisterInput{Contact: emailContact("user@kino.dom"), Password: "x"},
		)
		if !errors.Is(err, infra) {
			t.Errorf("err = %v, want the infra error", err)
		}
	})

	t.Run("outbox error propagates", func(t *testing.T) {
		t.Parallel()

		store := newUserStore().seed(&domain.User{ID: "u1", Email: "user@kino.dom"})
		ver, outbox := &fakeVerificationRepo{upsertOK: true}, &fakeOutbox{err: infra}
		svc := newRegSvc(store, ver, outbox)

		_, err := svc.Register(
			context.Background(),
			RegisterInput{Contact: emailContact("user@kino.dom"), Password: "x"},
		)
		if !errors.Is(err, infra) {
			t.Errorf("err = %v, want the infra error", err)
		}
	})
}

func TestRegistrationService_VerifyCode(t *testing.T) {
	t.Parallel()

	infra := errors.New("db down")
	in := VerifyInput{Contact: emailContact("user@kino.dom"), Code: "123456"}

	t.Run("missing code is not found", func(t *testing.T) {
		t.Parallel()

		svc := newRegSvc(newUserStore(), &fakeVerificationRepo{}, &fakeOutbox{})
		if err := svc.VerifyCode(context.Background(), in); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("err = %v, want ErrNotFound", err)
		}
	})

	t.Run("lookup infra error propagates", func(t *testing.T) {
		t.Parallel()

		ver := &fakeVerificationRepo{getErr: infra}
		svc := newRegSvc(newUserStore(), ver, &fakeOutbox{})
		if err := svc.VerifyCode(context.Background(), in); !errors.Is(err, infra) {
			t.Errorf("err = %v, want the infra error", err)
		}
	})

	t.Run("expired code is gone and deleted", func(t *testing.T) {
		t.Parallel()

		code := validCode()
		code.ExpiresAt = time.Now().Add(-time.Minute)
		ver := &fakeVerificationRepo{code: code}
		svc := newRegSvc(newUserStore(), ver, &fakeOutbox{})

		err := svc.VerifyCode(context.Background(), in)
		wantDomainKind(t, err, domain.KindGone, "code_expired")
		if ver.deleteCalls != 1 {
			t.Errorf("deleteCalls = %d, want 1", ver.deleteCalls)
		}
	})

	t.Run("expired code still gone when delete fails", func(t *testing.T) {
		t.Parallel()

		code := validCode()
		code.ExpiresAt = time.Now().Add(-time.Minute)
		ver := &fakeVerificationRepo{code: code, deleteErr: infra}
		svc := newRegSvc(newUserStore(), ver, &fakeOutbox{})

		wantDomainKind(t, svc.VerifyCode(context.Background(), in), domain.KindGone, "code_expired")
	})

	t.Run("too many attempts is rate limited", func(t *testing.T) {
		t.Parallel()

		code := validCode()
		code.Attempts = 5
		ver := &fakeVerificationRepo{code: code}
		svc := newRegSvc(newUserStore(), ver, &fakeOutbox{})

		wantDomainKind(t, svc.VerifyCode(context.Background(), in), domain.KindRateLimited, "code_blocked")
	})

	t.Run("wrong code increments attempts and is invalid", func(t *testing.T) {
		t.Parallel()

		ver := &fakeVerificationRepo{code: validCode()}
		svc := newRegSvc(newUserStore(), ver, &fakeOutbox{})

		err := svc.VerifyCode(context.Background(), VerifyInput{Contact: emailContact("user@kino.dom"), Code: "000000"})
		wantDomainKind(t, err, domain.KindValidation, "")
		if ver.incrCalls != 1 {
			t.Errorf("incrCalls = %d, want 1", ver.incrCalls)
		}
	})

	t.Run("wrong code still invalid when increment fails", func(t *testing.T) {
		t.Parallel()

		ver := &fakeVerificationRepo{code: validCode(), incrErr: infra}
		svc := newRegSvc(newUserStore(), ver, &fakeOutbox{})

		err := svc.VerifyCode(context.Background(), VerifyInput{Contact: emailContact("user@kino.dom"), Code: "000000"})
		wantDomainKind(t, err, domain.KindValidation, "")
	})

	t.Run("correct code verifies and deletes", func(t *testing.T) {
		t.Parallel()

		store := newUserStore().seed(&domain.User{ID: "u1", Email: "user@kino.dom"})
		ver := &fakeVerificationRepo{code: validCode()}
		svc := newRegSvc(store, ver, &fakeOutbox{})

		if err := svc.VerifyCode(context.Background(), in); err != nil {
			t.Fatalf("VerifyCode: %v", err)
		}
		if len(store.setVerified) != 1 || store.setVerified[0] != "user@kino.dom" {
			t.Errorf("setVerified = %v, want [user@kino.dom]", store.setVerified)
		}
		if ver.deleteCalls != 1 {
			t.Errorf("deleteCalls = %d, want 1", ver.deleteCalls)
		}
	})

	t.Run("set-verified error propagates", func(t *testing.T) {
		t.Parallel()

		store := newUserStore()
		store.setVerifiedErr = infra
		ver := &fakeVerificationRepo{code: validCode()}
		svc := newRegSvc(store, ver, &fakeOutbox{})

		if err := svc.VerifyCode(context.Background(), in); !errors.Is(err, infra) {
			t.Errorf("err = %v, want the infra error", err)
		}
	})

	t.Run("correct code succeeds even if cleanup delete fails", func(t *testing.T) {
		t.Parallel()

		store := newUserStore().seed(&domain.User{ID: "u1", Email: "user@kino.dom"})
		ver := &fakeVerificationRepo{code: validCode(), deleteErr: infra}
		svc := newRegSvc(store, ver, &fakeOutbox{})

		if err := svc.VerifyCode(context.Background(), in); err != nil {
			t.Errorf("VerifyCode = %v, want nil despite the delete error", err)
		}
	})
}

func TestRegistrationService_ResendCode(t *testing.T) {
	t.Parallel()

	infra := errors.New("db down")

	wantSyntheticStatus := func(t *testing.T, status *VerificationStatus, err error, outbox *fakeOutbox) {
		t.Helper()
		if err != nil {
			t.Fatalf("ResendCode err = %v, want nil (evasive)", err)
		}
		if status == nil || !status.ResendAfter.After(time.Now()) || !status.ExpiresAt.After(time.Now()) {
			t.Errorf("status = %+v, want synthetic timing in the future", status)
		}
		if outbox.calls != 0 {
			t.Errorf("outbox.calls = %d, want 0 (nothing sent for the evasive path)", outbox.calls)
		}
	}

	t.Run("unknown account returns synthetic timing without sending", func(t *testing.T) {
		t.Parallel()

		outbox := &fakeOutbox{}
		svc := newRegSvc(newUserStore(), &fakeVerificationRepo{}, outbox)

		status, err := svc.ResendCode(context.Background(), emailContact("ghost@kino.dom"))
		wantSyntheticStatus(t, status, err, outbox)
	})

	t.Run("verified account returns synthetic timing without sending", func(t *testing.T) {
		t.Parallel()

		store := newUserStore().seed(&domain.User{ID: "u1", Email: "user@kino.dom", VerifiedAt: nowPtr()})
		outbox := &fakeOutbox{}
		svc := newRegSvc(store, &fakeVerificationRepo{}, outbox)

		status, err := svc.ResendCode(context.Background(), emailContact("user@kino.dom"))
		wantSyntheticStatus(t, status, err, outbox)
	})

	t.Run("cooldown returns synthetic timing without leaking", func(t *testing.T) {
		t.Parallel()

		store := newUserStore().seed(&domain.User{ID: "u1", Email: "user@kino.dom"})
		outbox := &fakeOutbox{}
		svc := newRegSvc(store, &fakeVerificationRepo{upsertOK: false}, outbox)

		status, err := svc.ResendCode(context.Background(), emailContact("user@kino.dom"))
		wantSyntheticStatus(t, status, err, outbox)
	})

	t.Run("infra error propagates", func(t *testing.T) {
		t.Parallel()

		store := newUserStore()
		store.lookupErr = infra
		svc := newRegSvc(store, &fakeVerificationRepo{}, &fakeOutbox{})

		if _, err := svc.ResendCode(context.Background(), emailContact("user@kino.dom")); !errors.Is(err, infra) {
			t.Errorf("err = %v, want the infra error", err)
		}
	})

	t.Run("send infra error propagates", func(t *testing.T) {
		t.Parallel()

		store := newUserStore().seed(&domain.User{ID: "u1", Email: "user@kino.dom"})
		ver, outbox := &fakeVerificationRepo{upsertOK: true}, &fakeOutbox{err: infra}
		svc := newRegSvc(store, ver, outbox)

		if _, err := svc.ResendCode(context.Background(), emailContact("user@kino.dom")); !errors.Is(err, infra) {
			t.Errorf("err = %v, want the infra error from the send", err)
		}
	})

	t.Run("unverified account gets a fresh code", func(t *testing.T) {
		t.Parallel()

		store := newUserStore().seed(&domain.User{ID: "u1", Email: "user@kino.dom"})
		ver, outbox := &fakeVerificationRepo{upsertOK: true}, &fakeOutbox{}
		svc := newRegSvc(store, ver, outbox)

		status, err := svc.ResendCode(context.Background(), emailContact("USER@kino.dom"))
		if err != nil {
			t.Fatalf("ResendCode: %v", err)
		}
		if status == nil || outbox.calls != 1 {
			t.Errorf("status=%+v outbox.calls=%d, want a sent code with real timing", status, outbox.calls)
		}
	})
}
