# 01 — Basics: functions, control flow, loops

Go fundamentals. Implement each function in `basics.go` so the tests in
`basics_test.go` pass.

## Concepts in play

- **Function signatures**: `func Name(param type) returnType`.
- **Multiple return values**: `func divmod(a, b int) (int, int)` — Go idiom, used
  everywhere (especially `value, err`).
- **Loops**: Go has exactly one loop keyword: `for`. (`for i := 0; i < n; i++`,
  `for cond {}`, `for {}` infinite, and `for i, v := range slice`).
- **Conditionals**: `if`, `switch` (no `break` needed; cases don't fall through).
- **No unused variables/imports** — Go won't compile with them. This is a feature.

## Your task

Open `basics.go` and implement the five stubbed functions. Run:

```
go test ./exercises/01-basics/
```

until everything is green. Then `go vet ./exercises/01-basics/`.

## Hints

- `Max` of an empty slice: return `0, false` (the bool reports "was there a value?").
  This two-value "comma-ok" pattern is deeply idiomatic Go.
- `FizzBuzz` returns a `[]string` of length `n` (for 1..n).
- `Fib` should run in O(n) with a loop, not recursion — feel how cheap iteration is.
