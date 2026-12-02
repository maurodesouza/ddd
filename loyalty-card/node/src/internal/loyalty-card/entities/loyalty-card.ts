import { Email } from "../../shared/vo/email.ts"
import type { DomainError } from "../../shared/errors/domain-error.ts"
import { NotEnoughStampsError } from "../errors/not-enough-stamps-error.ts"

type ConstructorPayload = {
    email: Email,
    stamps: number
    redeemed: number
}

type CreatePayload = {
    email: string
}

type RestorePayload = {
    email: string
    stamps: number
    redeemed: number
}

const TOTAL_STAMPS_TO_REDEEM = 10

export class LoyaltyCard {
    private email: Email
    private stamps: number
    private redeemed: number

    private constructor(payload: ConstructorPayload) {
        this.email = payload.email
        this.stamps = payload.stamps
        this.redeemed = payload.redeemed
    }

    static create(payload: CreatePayload): [LoyaltyCard, undefined] | [undefined, DomainError] {
        const [email, emailError] = Email.create(payload.email)
        if (emailError) return [undefined, emailError]

        return [new LoyaltyCard({
            email,
            stamps: 0,
            redeemed: 0,
        }), undefined]
    }

    static restore(payload: RestorePayload): [LoyaltyCard, undefined] | [undefined, DomainError] {
        const [email, emailError] = Email.restore(payload.email)
        if (emailError) return [undefined, emailError]

        return [new LoyaltyCard({
            email,
            stamps: payload.stamps,
            redeemed: payload.redeemed,
        }), undefined]
    }


    addStamp(): void {
        this.stamps += 1
    }

    redeem(): DomainError | undefined  {
        if (!this.canRedeem()) return new NotEnoughStampsError()

        this.stamps -= TOTAL_STAMPS_TO_REDEEM
        this.redeemed += 1
    }

    canRedeem() {
        return this.stamps >= TOTAL_STAMPS_TO_REDEEM
    }

    getEmail() {
        return this.email.getValue()
    }

    getStamps() {
        return this.stamps
    }

    getRedeemed() {
        return this.redeemed
    }
}