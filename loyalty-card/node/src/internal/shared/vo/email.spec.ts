import assert from "node:assert/strict"
import { describe, it } from "node:test"

import { Email } from "./email.ts"

describe("Email", () => {
    it("normalizes the value (scenario 1)", () => {
        const [email, error] = Email.create("  Ana@Cafe.COM ")

        assert.equal(error, undefined)
        assert.ok(email)
        assert.equal(email.getValue(), "ana@cafe.com")
    })

    it("returns INVALID_EMAIL for invalid values (scenario 2)", () => {
        const invalids = [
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
        ]

        for (const value of invalids) {
            const [email, error] = Email.create(value)

            assert.equal(email, undefined, `value: ${JSON.stringify(value)}`)
            assert.equal(error?.code, "INVALID_EMAIL", `value: ${JSON.stringify(value)}`)
        }
    })

    it("compares by value (scenario 3)", () => {
        const [upper] = Email.create("ANA@cafe.com")
        const [lower] = Email.create("ana@cafe.com")
        const [other] = Email.create("bia@cafe.com")
        assert.ok(upper && lower && other)

        assert.ok(upper.equals(lower))
        assert.ok(!upper.equals(other))
    })
})
