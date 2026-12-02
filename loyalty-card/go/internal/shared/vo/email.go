package vo

import (
	"regexp"
	"strings"

	"github.com/maurodesouza/ddd/loyalty-card/go/internal/shared/apperr"
)

var emailRegex = regexp.MustCompile(`^[^@\s]+@[^@\s.]+(\.[^@\s.]+)+$`)

type Email struct {
	value string
}

func NewEmail(email string) (Email, error) {
	normalized := normalizeEmail(email)

	if err := validateEmail(normalized); err != nil {
		return Email{}, err
	}

	return Email{value: normalized}, nil
}

func RestoreEmail(email string) (Email, error) {
	return NewEmail(email)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validateEmail(email string) error {
	if !emailRegex.MatchString(email) {
		return apperr.ErrInvalidEmail
	}

	return nil
}

func (e Email) Value() string {
	return e.value
}

func (e Email) Equals(other Email) bool {
	return e.value == other.value
}
