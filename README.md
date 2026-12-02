# DDD

**Domain-Driven Design** exercises to implement by hand in **Node, Go, Rust, Python and Ruby**.

Each exercise is a small, independent domain, with a `README.md` that is the **source of truth**: the 5 implementations must behave exactly the same (same routes, same payloads, same error codes).

## Structure

```
ddd/
  <exercise>/
    README.md   # requirements (same contract for all languages)
    node/
    go/
    rust/
    python/
    ruby/
```

Each implementation is independent (its own `package.json`, `go.mod`, `Cargo.toml`, `pyproject.toml`, `Gemfile`).

## Exercises

The exercises go up **one step at a time**: each level adds **one** new concept, in a new domain. Each one should take 1 to 2 hours per language.

| Level | Exercise | New concept | Node | Go | Rust | Python | Ruby |
|---|---|---|---|---|---|---|---|
| 1 | [loyalty-card](loyalty-card/README.md) | Value Object, entity with invariants, domain errors (tests only) | ⬜ | ⬜ | ⬜ | ⬜ | ⬜ |

Next levels (one more concept each, with a new domain, defined when the previous one is done): in-memory repository + use cases → state machine → domain events → aggregate with child entities → thin HTTP layer.
