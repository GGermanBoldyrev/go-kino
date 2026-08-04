package validator_test

import (
	"errors"
	"testing"

	gpvalidator "github.com/go-playground/validator/v10"

	"github.com/GGermanBoldyrev/go-kino/pkg/validator"
)

type sample struct {
	Email   string `json:"email"   validate:"required,email"`
	Age     int    `json:"age"     validate:"gte=18"`
	Name    string `json:"name"    validate:"min=2,max=5"`
	Phone   string `json:"phone"   validate:"omitempty,e164"`
	Confirm string `json:"confirm" validate:"eqfield=Name"`
	Skip    string `json:"-"       validate:"required"`
	Plain   string `               validate:"required"`
}

func validSample() sample {
	return sample{Email: "a@b.io", Age: 21, Name: "ok", Confirm: "ok", Skip: "x", Plain: "y"}
}

func fieldMessage(t *testing.T, errs validator.ValidationErrors, field string) string {
	t.Helper()

	for _, fe := range errs {
		if fe.Field == field {
			return fe.Message
		}
	}
	t.Fatalf("no error for field %q in %v", field, errs)
	return ""
}

func asValidationErrors(t *testing.T, err error) validator.ValidationErrors {
	t.Helper()

	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		t.Fatalf("err = %v, want ValidationErrors", err)
	}
	return ve
}

func TestValidate_OK(t *testing.T) {
	t.Parallel()

	if err := validator.Validate(validSample()); err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

func TestValidate_Messages(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		mutate  func(*sample)
		field   string
		wantMsg string
	}{
		{"required", func(s *sample) { s.Email = "" }, "email", "email is required"},
		{"email format", func(s *sample) { s.Email = "not-an-email" }, "email", "invalid email format"},
		{"gte", func(s *sample) { s.Age = 17 }, "age", "age must be >= 18"},
		{"min", func(s *sample) { s.Name = "x" }, "name", "name must be at least 2"},
		{"max", func(s *sample) { s.Name = "toolong" }, "name", "name must be at most 5"},
		{
			"e164",
			func(s *sample) { s.Phone = "not-a-phone" },
			"phone",
			"invalid phone format (E.164, e.g. +79991234567)",
		},
		{"eqfield", func(s *sample) { s.Confirm = "different" }, "confirm", "confirm must match Name"},
		{"json dash uses field name", func(s *sample) { s.Skip = "" }, "Skip", "Skip is required"},
		{"untagged uses field name", func(s *sample) { s.Plain = "" }, "Plain", "Plain is required"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := validSample()
			tt.mutate(&s)

			errs := asValidationErrors(t, validator.Validate(s))
			if got := fieldMessage(t, errs, tt.field); got != tt.wantMsg {
				t.Errorf("message = %q, want %q", got, tt.wantMsg)
			}
		})
	}
}

func TestValidate_NonStructInput(t *testing.T) {
	t.Parallel()

	err := validator.Validate(42)
	if err == nil {
		t.Fatal("want error for non-struct input")
	}
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		t.Fatalf("err = %v, want a raw validator error, not ValidationErrors", err)
	}
}

func TestRegisterCustom_DefaultMessage(t *testing.T) {
	if err := validator.RegisterCustom("always_fails", func(gpvalidator.FieldLevel) bool { return false }); err != nil {
		t.Fatalf("RegisterCustom: %v", err)
	}

	type custom struct {
		Code string `json:"code" validate:"always_fails"`
	}
	errs := asValidationErrors(t, validator.Validate(custom{Code: "x"}))
	if got := fieldMessage(t, errs, "code"); got != "code is invalid" {
		t.Errorf("message = %q, want the default fallback", got)
	}
}

func TestValidationErrorHelpers(t *testing.T) {
	t.Parallel()

	errs := validator.NewValidationError("f", "m")
	if len(errs) != 1 || errs[0].Field != "f" || errs[0].Message != "m" {
		t.Errorf("NewValidationError = %v", errs)
	}
	if errs.Error() != "validation failed" {
		t.Errorf("Error() = %q", errs.Error())
	}
}
