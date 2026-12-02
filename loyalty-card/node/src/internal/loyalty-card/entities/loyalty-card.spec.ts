import assert from "node:assert/strict"
import { describe, it } from "node:test"

import { LoyaltyCard } from "./loyalty-card.ts"

function createCard(stamps = 0): LoyaltyCard {
    const [card, error] = LoyaltyCard.create({ email: "ana@cafe.com" })
    assert.equal(error, undefined)
    assert.ok(card)

    for (let i = 0; i < stamps; i++) card.addStamp()

    return card
}

describe("LoyaltyCard", () => {
    it("creates a new card (scenario 4)", () => {
        const card = createCard()

        assert.equal(card.getEmail(), "ana@cafe.com")
        assert.equal(card.getStamps(), 0)
        assert.equal(card.getRedeemed(), 0)
        assert.equal(card.canRedeem(), false)
    })

    it("keeps stamping past 10 (scenario 5)", () => {
        const card = createCard(10)

        assert.equal(card.getStamps(), 10)
        assert.equal(card.canRedeem(), true)

        card.addStamp()

        assert.equal(card.getStamps(), 11)
    })

    it("redeems a card with 10 stamps (scenario 6)", () => {
        const card = createCard(10)

        const error = card.redeem()

        assert.equal(error, undefined)
        assert.equal(card.getStamps(), 0)
        assert.equal(card.getRedeemed(), 1)

        for (let i = 0; i < 3; i++) card.addStamp()

        assert.equal(card.getStamps(), 3)
    })

    it("keeps the extra stamps after redeeming (scenario 7)", () => {
        const card = createCard(12)

        const error = card.redeem()

        assert.equal(error, undefined)
        assert.equal(card.getStamps(), 2)
        assert.equal(card.getRedeemed(), 1)
        assert.equal(card.canRedeem(), false)
    })

    it("returns NOT_ENOUGH_STAMPS when redeeming early (scenario 8)", () => {
        const card = createCard(9)

        const error = card.redeem()

        assert.equal(error?.code, "NOT_ENOUGH_STAMPS")
        assert.equal(card.getStamps(), 9)
        assert.equal(card.getRedeemed(), 0)
    })
})
