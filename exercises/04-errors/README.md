# 04 — Errors: errors as values, wrapping, `errors.Is` / `As`

Go has no exceptions for ordinary failures. **Errors are values** — an `error` is
just an interface (`interface { Error() string }`) you return and check explicitly.
This is one of Go's most distinctive (and initially annoying, then loved) traits.

## Concepts in play

- **Returning errors**: `func Div(a, b int) (int, error)`. Callers check
  `if err != nil`.
- **Sentinel errors**: package-level `var ErrNotFound = errors.New("not found")` you
  can compare against.
- **Wrapping**: `fmt.Errorf("loading config: %w", err)` wraps an error, preserving the
  chain. The `%w` verb is the key.
- **Inspecting**: `errors.Is(err, ErrNotFound)` walks the wrap chain to test identity;
  `errors.As(err, &target)` extracts a specific error *type* from the chain.
- **Custom error types**: a struct with an `Error() string` method, carrying
  structured context (e.g. the offending field).
- **`panic` is NOT for normal errors** — only for unrecoverable programmer bugs.

## Your task

In `errors.go`:

1. Implement `Div` returning `ErrDivByZero` (a sentinel) when dividing by zero.
2. Implement `LookupUser` returning a wrapped `ErrUserNotFound`.
3. Implement the `ValidationError` custom type and `Validate`.

```
go test ./exercises/04-errors/
```

## Hints

- Return the sentinel directly: `return 0, ErrDivByZero`. The test uses
  `errors.Is(err, ErrDivByZero)`.
- Wrap with context: `fmt.Errorf("lookup %q: %w", id, ErrUserNotFound)`. `errors.Is`
  still finds `ErrUserNotFound` through the wrap.
- `ValidationError` needs an `Error() string` method to satisfy the `error`
  interface. The test uses `errors.As` to pull it back out and read its `.Field`.
