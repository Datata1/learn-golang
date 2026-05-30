# 03 — Interfaces: implicit satisfaction & small interfaces

Interfaces are the soul of idiomatic Go. A type satisfies an interface **just by
having the right methods** — there is no `implements` keyword. This is *structural*
(implicit) satisfaction.

## Concepts in play

- **Defining an interface**: `type Shape interface { Area() float64 }`.
- **Implicit satisfaction**: any type with an `Area() float64` method *is* a `Shape`.
  No declaration needed.
- **Small interfaces win**: the stdlib's most reused interface, `io.Writer`, has one
  method. "The bigger the interface, the weaker the abstraction" (Go Proverb).
- **Polymorphism via interfaces**: a `[]Shape` can hold circles and rectangles.
- **Implementing a stdlib interface**: you'll implement `io.Writer` (the
  `Write([]byte) (int, error)` method) — once you do, your type works with
  `fmt.Fprintf`, `io.Copy`, and the entire I/O ecosystem for free.

## Your task

In `interfaces.go`:

1. Make `Circle` and `Rect` satisfy the `Shape` interface by implementing `Area`.
2. Implement `TotalArea(shapes []Shape) float64`.
3. Implement `CountingWriter`, a type that satisfies `io.Writer` and counts the total
   bytes written through it.

```
go test ./exercises/03-interfaces/
```

## Hints

- You never write "Circle implements Shape" — you just give `Circle` an
  `Area() float64` method and it works.
- `CountingWriter.Write` must return `(len(p), nil)` and add `len(p)` to its total.
  Run the test to see it used with `fmt.Fprintf` — that's the payoff of satisfying a
  standard interface.
- `go doc io.Writer` to read the exact method signature you must match.
