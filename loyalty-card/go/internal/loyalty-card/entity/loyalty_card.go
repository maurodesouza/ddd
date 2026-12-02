package entity

import "github.com/maurodesouza/ddd/loyalty-card/go/internal/shared/vo"

const totalStampsToRedeem = 10

type LoyaltyCard struct {
	email    vo.Email
	stamps   int
	redeemed int
}

type NewLoyaltyCardPayload struct {
	Email string
}

type RestoreLoyaltyCardPayload struct {
	Email    string
	Stamps   int
	Redeemed int
}

func NewLoyaltyCard(payload NewLoyaltyCardPayload) (LoyaltyCard, error) {
	email, err := vo.NewEmail(payload.Email)
	if err != nil {
		return LoyaltyCard{}, err
	}

	return LoyaltyCard{email: email}, nil
}

func RestoreLoyaltyCard(payload RestoreLoyaltyCardPayload) (LoyaltyCard, error) {
	email, err := vo.RestoreEmail(payload.Email)
	if err != nil {
		return LoyaltyCard{}, err
	}

	return LoyaltyCard{
		email:    email,
		stamps:   payload.Stamps,
		redeemed: payload.Redeemed,
	}, nil
}

func (c *LoyaltyCard) AddStamp() {
	c.stamps++
}

func (c *LoyaltyCard) Redeem() error {
	if !c.CanRedeem() {
		return ErrNotEnoughStamps
	}

	c.stamps -= totalStampsToRedeem
	c.redeemed++

	return nil
}

func (c *LoyaltyCard) CanRedeem() bool {
	return c.stamps >= totalStampsToRedeem
}

func (c *LoyaltyCard) Email() string {
	return c.email.Value()
}

func (c *LoyaltyCard) Stamps() int {
	return c.stamps
}

func (c *LoyaltyCard) Redeemed() int {
	return c.redeemed
}
