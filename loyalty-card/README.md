# DDD › Loyalty Card

**Level 1.** A coffee shop loyalty card: every coffee you buy gives you a stamp, and with 10 stamps you get a free coffee. It's the smallest DDD exercise possible: **one Value Object, one entity with invariants, and domain errors**, all covered by tests. No HTTP, no repository and no events.

Target time: **1 to 2 hours per language**.

## Learning goals

In each language, practice only the basics:

- Create the project and run tests in the language's ecosystem.
- An immutable **Value Object** that validates itself on creation and has equality by value (`Email`).
- An **entity** that protects its own rules (`LoyaltyCard`): nobody outside changes its state without going through a method.
- **Domain errors** with a `code`, in the idiomatic way of the language (exception, `error`, `Result`...).

## Out of scope

- HTTP, CLI, database, repository, use cases and events. The "interface" of this exercise is **the tests**.
- ID generation: the card is identified by the customer's email.
- Dates and times.

---

## Domain

### Ubiquitous language

| Term | Meaning |
|---|---|
| **LoyaltyCard** | Entity. A customer's loyalty card. |
| **Email** | Value Object. The customer's email, which also identifies the card. |
| **Stamp** | A stamp, earned for each coffee bought. |
| **Redeem** | Trade 10 stamps for a free coffee. |

### Value Object: Email

1. Applies `trim` and converts to lowercase.
2. After that, it's valid if the **whole** value matches the regex below:

   ```
   ^[^@\s]+@[^@\s.]+(\.[^@\s.]+)+$
   ```

   In other words:
   - it has **exactly one** `@` and no spaces;
   - the part before the `@` is not empty;
   - the part after the `@` has at least two parts split by `.`, none of them empty (it doesn't start or end with `.` and has no `..`).
3. If it's invalid (empty included) → `INVALID_EMAIL`.
4. Equality by value (`equals`): `"  Ana@Cafe.com "` and `"ana@cafe.com"` are equal.

> Use the same regex in all 5 languages, and make sure it matches the **whole** value: in Ruby, `^`/`$` mean start/end of **line**, so use `\A`/`\z`; in Python, use `re.fullmatch`; in Go, `regexp.MustCompile` in a package-level variable; in Rust, the `regex` crate, which is not part of the standard library.

### Entity: LoyaltyCard

| Field | Type | Initial value |
|---|---|---|
| `email` | Email | given on creation |
| `stamps` | integer `>= 0` | `0` |
| `redeemed` | integer `>= 0` | `0` |

| Operation | Rule | Error |
|---|---|---|
| `create(email)` | creates the card with `stamps = 0` and `redeemed = 0` | `INVALID_EMAIL` |
| `addStamp()` | adds 1 stamp, **no limit** | — |
| `redeem()` | needs **at least 10** stamps; subtracts `10` from `stamps` and adds 1 to `redeemed` | `NOT_ENOUGH_STAMPS` |
| `canRedeem()` | returns `true` if `stamps >= 10` | — |

Invariant: `stamps` and `redeemed` are never negative, and no field can be changed from outside the entity.

> Why there's no limit of 10: the customer doesn't have to redeem as soon as the card is complete. If two purchases hit the same card, the second one can't fail just because the first one reached 10. The extra stamps are kept and stay on the card after the redeem.

### Errors

| Code | When |
|---|---|
| `INVALID_EMAIL` | invalid email on creation |
| `NOT_ENOUGH_STAMPS` | `redeem()` with less than 10 stamps |

---

## Acceptance scenarios

Each scenario becomes **one test**, with the same values in all 5 languages.

1. **Normalized email:** `Email("  Ana@Cafe.COM ")` → value `"ana@cafe.com"`.
2. **Invalid emails:** `""`, `"   "`, `"ana"`, `"@cafe.com"`, `"ana@@cafe.com"`, `"ana b@cafe.com"`, `"ana@cafe"`, `"ana@.com"`, `"ana@cafe."`, `"ana@.cafe.com"`, `"ana@cafe.com."` and `"ana@cafe..com"` → `INVALID_EMAIL`.
3. **Equality:** `Email("ANA@cafe.com")` is equal to `Email("ana@cafe.com")`, and different from `Email("bia@cafe.com")`.
4. **New card:** `create("ana@cafe.com")` → `stamps = 0`, `redeemed = 0`, `canRedeem() = false`.
5. **Stamping past 10:** 10 × `addStamp()` → `stamps = 10`, `canRedeem() = true`. The 11th `addStamp()` → `stamps = 11`, no error.
6. **Redeem:** with 10 stamps, `redeem()` → `stamps = 0` and `redeemed = 1`. Then, 3 × `addStamp()` → `stamps = 3`.
7. **Redeem with extra stamps:** with 12 stamps, `redeem()` → `stamps = 2`, `redeemed = 1` and `canRedeem() = false`.
8. **Early redeem:** with 9 stamps, `redeem()` → `NOT_ENOUGH_STAMPS`, `stamps` stays `9` and `redeemed` stays `0`.

## Suggested structure

Two domain files and one test file are enough:

```
email            # VO
loyalty-card     # entity
errors           # domain errors with code
tests
```

## Suggested stack per language

| Language | Tests | What it practices |
|---|---|---|
| Node (TS) | `node:test` | baseline; `private`/`readonly`, error class with `code` |
| Go | `go test` | struct with unexported fields, `NewX` constructor, errors as values (`errors.Is`) |
| Rust | `cargo test` | `struct` without `pub` fields, `Result<T, E>`, error `enum`, `#[derive(PartialEq)]` |
| Python | `pytest` | `@dataclass(frozen=True)` for the VO, exception with `code`, `pytest.raises` |
| Ruby | Minitest | `Data.define` for the VO, `attr_reader` without writer, exception with `code`, `assert_raises` |

## Definition of done (per language)

- [ ] The 8 acceptance scenarios pass as tests.
- [ ] It's not possible to change `stamps` or `redeemed` from outside the entity.
- [ ] A short `README.md` in the language folder: how to run the tests and what felt weird in the ecosystem.
