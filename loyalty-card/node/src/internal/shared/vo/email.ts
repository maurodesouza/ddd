import type { DomainError } from "../errors/domain-error.ts";
import { InvalidEmailError } from "../errors/invalid-email-error.ts";

const EMAIL_REGEX = /^[^@\s]+@[^@\s.]+(\.[^@\s.]+)+$/;

export class Email {
	private readonly value: string;

	private constructor(value: string) {
		this.value = value;
	}

	static create(value?: string): [Email, undefined] | [undefined, DomainError] {
        const email = Email.normalize(value)
		const error = Email.validate(email);

		if (!!error) return [undefined, error];
		return [new Email(email!), undefined];
	}

	static restore(value?: string): [Email, undefined] | [undefined, DomainError] {
        const email = Email.normalize(value)
		const error = Email.validate(email);

		if (!!error) return [undefined, error];
		return [new Email(email!), undefined];
	}

	getValue(): string {
		return this.value;
	}

	equals(other: Email): boolean {
		return this.value === other.value;
	}

    private static normalize(value?: string) {
        return value?.trim?.().toLowerCase?.()
    }

	private static validate(value?: string): DomainError | undefined {
		const isValid = !!value && EMAIL_REGEX.test(value);

		return isValid ? undefined : new InvalidEmailError();
	}
}
