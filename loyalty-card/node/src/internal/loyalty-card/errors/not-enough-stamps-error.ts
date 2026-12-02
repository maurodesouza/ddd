import { DomainError } from "../../shared/errors/domain-error.ts";

export class NotEnoughStampsError extends DomainError {
	static readonly CODE = "NOT_ENOUGH_STAMPS";

	constructor() {
		super(NotEnoughStampsError.CODE, "loyalty card does not have enough stamps to redeem");
	}
}
