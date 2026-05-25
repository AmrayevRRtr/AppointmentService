package httputil

import (
	"testing"
)

func TestValidateEmail(t *testing.T) {
	if errs := ValidateEmail("bad"); len(errs) == 0 {
		t.Fatal("expected invalid email error")
	}
	if errs := ValidateEmail("user@example.com"); len(errs) != 0 {
		t.Fatalf("expected valid email, got %v", errs)
	}
}

func TestValidateRating(t *testing.T) {
	if errs := ValidateRating(0); len(errs) == 0 {
		t.Fatal("expected rating error")
	}
	if errs := ValidateRating(3); len(errs) != 0 {
		t.Fatalf("expected valid rating, got %v", errs)
	}
}

func TestValidateSlotGenerate(t *testing.T) {
	_, errs := ValidateSlotGenerate(1, "2099-01-01", 9, 18, 30)
	if len(errs) != 0 {
		t.Fatalf("expected valid slot input, got %v", errs)
	}

	_, errs = ValidateSlotGenerate(0, "bad-date", 9, 8, 0)
	if len(errs) < 3 {
		t.Fatalf("expected multiple validation errors, got %v", errs)
	}
}
