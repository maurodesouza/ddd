package entity_test

import (
	"errors"
	"testing"

	"github.com/maurodesouza/ddd/loyalty-card/go/internal/loyalty-card/entity"
)

func TestNewLoyaltyCard(t *testing.T) {
	card := newCard(t, 0)

	if got, want := card.Email(), "ana@cafe.com"; got != want {
		t.Errorf("Email() = %q, want %q", got, want)
	}

	assertStamps(t, &card, 0)
	assertRedeemed(t, &card, 0)
	assertCanRedeem(t, &card, false)
}

func TestLoyaltyCard_AddStamp(t *testing.T) {
	t.Run("keeps stamping past 10", func(t *testing.T) {
		card := newCard(t, 10)

		assertStamps(t, &card, 10)
		assertCanRedeem(t, &card, true)

		card.AddStamp()

		assertStamps(t, &card, 11)
	})
}

func TestLoyaltyCard_Redeem(t *testing.T) {
	t.Run("redeems a card with 10 stamps", func(t *testing.T) {
		card := newCard(t, 10)

		if err := card.Redeem(); err != nil {
			t.Fatalf("Redeem: unexpected error: %v", err)
		}

		assertStamps(t, &card, 0)
		assertRedeemed(t, &card, 1)

		for range 3 {
			card.AddStamp()
		}

		assertStamps(t, &card, 3)
	})

	t.Run("keeps the extra stamps", func(t *testing.T) {
		card := newCard(t, 12)

		if err := card.Redeem(); err != nil {
			t.Fatalf("Redeem: unexpected error: %v", err)
		}

		assertStamps(t, &card, 2)
		assertRedeemed(t, &card, 1)
		assertCanRedeem(t, &card, false)
	})

	t.Run("returns ErrNotEnoughStamps when redeeming early", func(t *testing.T) {
		card := newCard(t, 9)

		err := card.Redeem()

		if !errors.Is(err, entity.ErrNotEnoughStamps) {
			t.Errorf("Redeem() error = %v, want %v", err, entity.ErrNotEnoughStamps)
		}

		assertStamps(t, &card, 9)
		assertRedeemed(t, &card, 0)
	})
}

func newCard(t *testing.T, stamps int) entity.LoyaltyCard {
	t.Helper()

	card, err := entity.NewLoyaltyCard(entity.NewLoyaltyCardPayload{Email: "ana@cafe.com"})
	if err != nil {
		t.Fatalf("NewLoyaltyCard: unexpected error: %v", err)
	}

	for range stamps {
		card.AddStamp()
	}

	return card
}

func assertStamps(t *testing.T, card *entity.LoyaltyCard, want int) {
	t.Helper()

	if got := card.Stamps(); got != want {
		t.Errorf("Stamps() = %d, want %d", got, want)
	}
}

func assertRedeemed(t *testing.T, card *entity.LoyaltyCard, want int) {
	t.Helper()

	if got := card.Redeemed(); got != want {
		t.Errorf("Redeemed() = %d, want %d", got, want)
	}
}

func assertCanRedeem(t *testing.T, card *entity.LoyaltyCard, want bool) {
	t.Helper()

	if got := card.CanRedeem(); got != want {
		t.Errorf("CanRedeem() = %t, want %t", got, want)
	}
}
