# 06 — Generics: type parameters & constraints

Generics (Go 1.18+) let you write functions and types parameterized over types,
without losing type safety or resorting to `interface{}` + casts.

## Concepts in play

- **Type parameters**: `func Map[T, U any](s []T, f func(T) U) []U`. `T` and `U` are
  type parameters; `any` is the constraint (alias for `interface{}`).
- **Constraints**: an interface used as a constraint limits what types are allowed.
  `comparable` allows `==`. You can define your own, e.g. a `Number` constraint with a
  type set `~int | ~float64`.
- **Type inference**: usually you call `Map(xs, f)` and the compiler infers `T`/`U`.
- **When NOT to use generics**: if an interface with a method does the job, prefer it.
  "A little copying is better than a little dependency." Generics shine for
  *container/algorithm* code like this.

## Your task

In `generics.go`, implement the classic functional trio plus helpers:

1. `Map[T, U]` — transform each element.
2. `Filter[T]` — keep elements passing a predicate.
3. `Reduce[T, U]` — fold a slice into a single accumulated value.
4. `Sum[T Number]` — sum a slice of any numeric type, using a custom constraint.
5. `Keys[K comparable, V any]` — the keys of a map as a slice.

```
go test ./exercises/06-generics/
```

## Hints

- `Map` allocates the result with `make([]U, len(s))` (you know the length up front —
  preallocating is good Go).
- The `Number` constraint is already declared for you; just use it as the constraint
  on `Sum`'s type parameter.
- For `Keys`, map iteration order is random, so the test sorts before comparing.
