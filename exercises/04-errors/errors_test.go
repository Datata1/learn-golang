package errs

import (
	"errors"
	"strings"
	"testing"
)

func TestDiv(t *testing.T) {
	got, err := Div(10, 2)
	if err != nil || got != 5 {
		t.Fatalf("Div(10,2) = (%d, %v); want (5, nil)", got, err)
	}

	_, err = Div(1, 0)
	if !errors.Is(err, ErrDivByZero) {
		t.Errorf("Div(1,0) err = %v; want errors.Is(...ErrDivByZero) == true", err)
	}
}

func TestLookupUser(t *testing.T) {
	name, err := LookupUser("u1")
	if err != nil || name != "Ada" {
		t.Fatalf("LookupUser(u1) = (%q, %v); want (Ada, nil)", name, err)
	}

	_, err = LookupUser("nope")
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("LookupUser(nope): errors.Is(err, ErrUserNotFound) = false; err = %v", err)
	}
	// The wrap should add context (the id), so the message is richer than the bare sentinel.
	if !strings.Contains(err.Error(), "nope") {
		t.Errorf("error message %q should mention the id \"nope\"", err.Error())
	}
}

func TestValidate(t *testing.T) {
	if err := Validate("Ada", 30); err != nil {
		t.Errorf("Validate(Ada, 30) = %v; want nil", err)
	}

	err := Validate("", 30)
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("Validate(\"\",30): errors.As to *ValidationError failed; err = %v", err)
	}
	if ve.Field != "name" {
		t.Errorf("empty name should fail field \"name\"; got %q", ve.Field)
	}

	err = Validate("Ada", -1)
	if !errors.As(err, &ve) || ve.Field != "age" {
		t.Errorf("negative age should yield ValidationError on field \"age\"; got %v", err)
	}
}
