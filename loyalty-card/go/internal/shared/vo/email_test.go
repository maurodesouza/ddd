package vo_test

import (
	"errors"
	"testing"

	"github.com/maurodesouza/ddd/loyalty-card/go/internal/shared/apperr"
	"github.com/maurodesouza/ddd/loyalty-card/go/internal/shared/vo"
)

func TestNewEmail(t *testing.T) {
	t.Run("normalizes the value", func(t *testing.T) {
		email, err := vo.NewEmail("  Ana@Cafe.COM ")
		if err != nil {
			t.Fatalf("NewEmail: unexpected error: %v", err)
		}

		if got, want := email.Value(), "ana@cafe.com"; got != want {
			t.Errorf("Value() = %q, want %q", got, want)
		}
	})

	t.Run("returns ErrInvalidEmail for invalid values", func(t *testing.T) {
		invalids := []string{
			"",
			"   ",
			"ana",
			"@cafe.com",
			"ana@@cafe.com",
			"ana b@cafe.com",
			"ana@cafe",
			"ana@.com",
			"ana@cafe.",
			"ana@.cafe.com",
			"ana@cafe.com.",
			"ana@cafe..com",
		}

		for _, value := range invalids {
			t.Run(value, func(t *testing.T) {
				_, err := vo.NewEmail(value)

				if !errors.Is(err, apperr.ErrInvalidEmail) {
					t.Errorf("NewEmail(%q) error = %v, want %v", value, err, apperr.ErrInvalidEmail)
				}
			})
		}
	})
}

func TestEmail_Equals(t *testing.T) {
	upper := mustNewEmail(t, "ANA@cafe.com")
	lower := mustNewEmail(t, "ana@cafe.com")
	other := mustNewEmail(t, "bia@cafe.com")

	if !upper.Equals(lower) {
		t.Errorf("%q.Equals(%q) = false, want true", upper.Value(), lower.Value())
	}

	if upper.Equals(other) {
		t.Errorf("%q.Equals(%q) = true, want false", upper.Value(), other.Value())
	}
}

func mustNewEmail(t *testing.T, value string) vo.Email {
	t.Helper()

	email, err := vo.NewEmail(value)
	if err != nil {
		t.Fatalf("NewEmail(%q): unexpected error: %v", value, err)
	}

	return email
}
