package apperr

import "errors"

var (
	ErrDomain   = errors.New("domain error")
	ErrConflict = errors.New("conflict error")
	ErrNotFound = errors.New("not found error")
)

type Error struct {
	Code    string
	Message string
	Kind    error
}

func (e *Error) Error() string {
	return e.Message
}

func (e *Error) Unwrap() error {
	return e.Kind
}

var ErrInvalidEmail = &Error{
	Code:    "INVALID_EMAIL",
	Message: "invalid email",
	Kind:    ErrDomain,
}
