package va

import (
	"strings"
	"testing"
)

type signUp struct {
	Email string `validate:"required,email"`
	Age   int    `validate:"gte=18"`
}

func TestStructValid(t *testing.T) {
	if err := Struct(signUp{Email: "a@b.com", Age: 20}); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestStructInvalid(t *testing.T) {
	err := Struct(signUp{Email: "not-an-email", Age: 10})
	if err == nil {
		t.Fatal("expected validation error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "[Email") || !strings.Contains(msg, "email") {
		t.Errorf("error should mention Email/email, got %q", msg)
	}
	if !strings.Contains(msg, "[Age") || !strings.Contains(msg, "gte-18") {
		t.Errorf("error should mention Age/gte-18, got %q", msg)
	}
}

func TestStructNilData(t *testing.T) {
	if err := Struct((*signUp)(nil)); err == nil {
		t.Fatal("expected error for nil pointer")
	}
}

// TestStructNameTag covers reporting a struct tag (e.g. a config key) instead
// of the Go field, including the fallback for a field without that tag.
func TestStructNameTag(t *testing.T) {
	type config struct {
		Secret string `cfg:"jwt.secret.adm" validate:"required,len=32"`
		Host   string `validate:"required"`
	}
	err := Struct(config{Secret: "short"}, "cfg")
	if err == nil {
		t.Fatal("expected validation errors")
	}
	msg := err.Error()
	if !strings.Contains(msg, "[jwt.secret.adm:***]:[len-32]") {
		t.Errorf("tag name should be reported and redacted, got %q", msg)
	}
	if !strings.Contains(msg, "[Host]:[required]") {
		t.Errorf("tag-less field should keep its Go name, got %q", msg)
	}
}

// TestErrorsNameTag covers the value-free API naming fields through a tag.
func TestErrorsNameTag(t *testing.T) {
	type config struct {
		Port int `cfg:"app.port" validate:"gt=0"`
	}
	errs, err := Errors(config{}, "cfg")
	if err != nil {
		t.Fatalf("Errors: %v", err)
	}
	if len(errs) != 1 {
		t.Fatalf("got %d field errors, want 1", len(errs))
	}
	if got := errs[0]; got.Field != "app.port" || got.Tag != "gt" || got.Param != "0" {
		t.Errorf("FieldError = %+v, want {app.port gt 0}", got)
	}
}

func TestVar(t *testing.T) {
	if err := Var("admin@example.com", "required,email"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err := Var("bad", "email"); err == nil {
		t.Error("expected error for invalid email")
	}
}
