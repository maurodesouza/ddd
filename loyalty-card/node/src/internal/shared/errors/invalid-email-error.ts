import { DomainError } from "./domain-error.ts";

export class InvalidEmailError extends DomainError {
	static readonly CODE = "INVALID_EMAIL";

	constructor() {
		super(InvalidEmailError.CODE, "email is invalid");
	}
}
