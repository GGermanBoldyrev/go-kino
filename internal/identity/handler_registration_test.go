package identity

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

func TestRegistrationHandler_Register(t *testing.T) {
	t.Parallel()

	t.Run("success is 201 with resend timing and forwards the input", func(t *testing.T) {
		t.Parallel()

		svc := &fakeRegistrationService{status: &VerificationStatus{
			ResendAfter: time.Now().Add(time.Minute),
			ExpiresAt:   time.Now().Add(15 * time.Minute),
		}}
		h := NewRegistrationHandler(svc)

		rec := httptest.NewRecorder()
		h.register(rec, httptest.NewRequest(
			http.MethodPost,
			"/registration",
			strings.NewReader(
				`{"email":"new@kino.dom","password":"secret123","password_confirmation":"secret123","data_policy":true}`,
			),
		))

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201; body: %s", rec.Code, rec.Body.String())
		}
		if svc.gotRegister.Contact.Value != "new@kino.dom" || !svc.gotRegister.DataPolicy {
			t.Errorf("service got %+v, want the forwarded input", svc.gotRegister)
		}
		data := dataObject(t, rec)
		if data["resend_after"] == nil || data["expires_at"] == nil {
			t.Errorf("data = %v, want resend_after and expires_at present", data)
		}
	})

	t.Run("phone registration is 201", func(t *testing.T) {
		t.Parallel()

		svc := &fakeRegistrationService{status: &VerificationStatus{
			ResendAfter: time.Now().Add(time.Minute), ExpiresAt: time.Now().Add(15 * time.Minute),
		}}
		h := NewRegistrationHandler(svc)

		rec := httptest.NewRecorder()
		h.register(rec, httptest.NewRequest(http.MethodPost, "/registration",
			strings.NewReader(
				`{"phone":"+79991234567","password":"secret123","password_confirmation":"secret123","data_policy":true}`,
			)))

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201; body: %s", rec.Code, rec.Body.String())
		}
		if svc.gotRegister.Contact.Channel != domain.ChannelPhone {
			t.Errorf("channel = %q, want phone", svc.gotRegister.Contact.Channel)
		}
	})

	t.Run("data_policy false is 422", func(t *testing.T) {
		t.Parallel()

		h := NewRegistrationHandler(&fakeRegistrationService{})

		rec := httptest.NewRecorder()
		h.register(rec, httptest.NewRequest(
			http.MethodPost,
			"/registration",
			strings.NewReader(
				`{"email":"new@kino.dom","password":"secret123","password_confirmation":"secret123","data_policy":false}`,
			),
		))

		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, want 422", rec.Code)
		}
	})

	t.Run("password mismatch is 422", func(t *testing.T) {
		t.Parallel()

		h := NewRegistrationHandler(&fakeRegistrationService{})

		rec := httptest.NewRecorder()
		h.register(rec, httptest.NewRequest(http.MethodPost, "/registration",
			strings.NewReader(
				`{"email":"new@kino.dom","password":"secret123","password_confirmation":"nope1234","data_policy":true}`,
			)))

		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, want 422", rec.Code)
		}
	})

	t.Run("neither email nor phone is 422", func(t *testing.T) {
		t.Parallel()

		h := NewRegistrationHandler(&fakeRegistrationService{})

		rec := httptest.NewRecorder()
		h.register(rec, httptest.NewRequest(http.MethodPost, "/registration",
			strings.NewReader(`{"password":"secret123","password_confirmation":"secret123","data_policy":true}`)))

		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, want 422", rec.Code)
		}
	})

	t.Run("service conflict maps to 409", func(t *testing.T) {
		t.Parallel()

		svc := &fakeRegistrationService{registerErr: domain.Conflict("email_taken", "taken")}
		h := NewRegistrationHandler(svc)

		rec := httptest.NewRecorder()
		h.register(rec, httptest.NewRequest(
			http.MethodPost,
			"/registration",
			strings.NewReader(
				`{"email":"new@kino.dom","password":"secret123","password_confirmation":"secret123","data_policy":true}`,
			),
		))

		if rec.Code != http.StatusConflict {
			t.Errorf("status = %d, want 409", rec.Code)
		}
	})
}

func TestRegistrationHandler_Verify(t *testing.T) {
	t.Parallel()

	t.Run("success is 200", func(t *testing.T) {
		t.Parallel()

		svc := &fakeRegistrationService{}
		h := NewRegistrationHandler(svc)

		rec := httptest.NewRecorder()
		h.verify(rec, httptest.NewRequest(http.MethodPost, "/verify",
			strings.NewReader(`{"email":"user@kino.dom","code":"123456"}`)))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body.String())
		}
		if svc.gotVerify.Code != "123456" {
			t.Errorf("service got code %q, want it forwarded", svc.gotVerify.Code)
		}
	})

	t.Run("bad code length is 422", func(t *testing.T) {
		t.Parallel()

		h := NewRegistrationHandler(&fakeRegistrationService{})

		rec := httptest.NewRecorder()
		h.verify(rec, httptest.NewRequest(http.MethodPost, "/verify",
			strings.NewReader(`{"email":"user@kino.dom","code":"12"}`)))

		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, want 422", rec.Code)
		}
	})

	t.Run("neither email nor phone is 422", func(t *testing.T) {
		t.Parallel()

		h := NewRegistrationHandler(&fakeRegistrationService{})

		rec := httptest.NewRecorder()
		h.verify(rec, httptest.NewRequest(http.MethodPost, "/verify",
			strings.NewReader(`{"code":"123456"}`)))

		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, want 422", rec.Code)
		}
	})

	t.Run("service error maps by kind", func(t *testing.T) {
		t.Parallel()

		svc := &fakeRegistrationService{verifyErr: domain.Gone("code_expired", "expired")}
		h := NewRegistrationHandler(svc)

		rec := httptest.NewRecorder()
		h.verify(rec, httptest.NewRequest(http.MethodPost, "/verify",
			strings.NewReader(`{"email":"user@kino.dom","code":"123456"}`)))

		if rec.Code != http.StatusGone {
			t.Errorf("status = %d, want 410", rec.Code)
		}
	})
}

func TestRegistrationHandler_ResendCode(t *testing.T) {
	t.Parallel()

	t.Run("success is 200 with timing", func(t *testing.T) {
		t.Parallel()

		svc := &fakeRegistrationService{status: &VerificationStatus{
			ResendAfter: time.Now().Add(time.Minute), ExpiresAt: time.Now().Add(15 * time.Minute),
		}}
		h := NewRegistrationHandler(svc)

		rec := httptest.NewRecorder()
		h.resendCode(rec, httptest.NewRequest(http.MethodPost, "/resend",
			strings.NewReader(`{"email":"user@kino.dom"}`)))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body.String())
		}
		if svc.gotResend.Value != "user@kino.dom" {
			t.Errorf("service got %q, want the forwarded email", svc.gotResend.Value)
		}
		if data := dataObject(t, rec); data["resend_after"] == nil {
			t.Errorf("data = %v, want resend_after present", data)
		}
	})

	t.Run("invalid email is 422", func(t *testing.T) {
		t.Parallel()

		h := NewRegistrationHandler(&fakeRegistrationService{})

		rec := httptest.NewRecorder()
		h.resendCode(rec, httptest.NewRequest(http.MethodPost, "/resend",
			strings.NewReader(`{"email":"not-an-email"}`)))

		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, want 422", rec.Code)
		}
	})

	t.Run("neither email nor phone is 422", func(t *testing.T) {
		t.Parallel()

		h := NewRegistrationHandler(&fakeRegistrationService{})

		rec := httptest.NewRecorder()
		h.resendCode(rec, httptest.NewRequest(http.MethodPost, "/resend", strings.NewReader(`{}`)))

		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, want 422", rec.Code)
		}
	})

	t.Run("service error is surfaced", func(t *testing.T) {
		t.Parallel()

		svc := &fakeRegistrationService{resendErr: errors.New("db down")}
		h := NewRegistrationHandler(svc)

		rec := httptest.NewRecorder()
		h.resendCode(rec, httptest.NewRequest(http.MethodPost, "/resend",
			strings.NewReader(`{"email":"user@kino.dom"}`)))

		if rec.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", rec.Code)
		}
	})
}
