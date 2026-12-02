package entity

import "github.com/maurodesouza/ddd/loyalty-card/go/internal/shared/apperr"

var ErrNotEnoughStamps = &apperr.Error{
	Code:    "NOT_ENOUGH_STAMPS",
	Message: "not enough stamps to redeem",
	Kind:    apperr.ErrDomain,
}
