# 02 — Structs & methods: value vs pointer receivers, embedding

Go has no classes. You model data with **structs** and attach behavior with
**methods**. There's no inheritance — you reuse via **composition** (embedding).

## Concepts in play

- **Struct definition & literals**: `type Point struct { X, Y int }`,
  `Point{X: 1, Y: 2}`.
- **Methods**: `func (p Point) Add(q Point) Point` — the `(p Point)` is the receiver.
- **Value vs pointer receivers**: a *value* receiver gets a copy (mutations don't
  stick); a *pointer* receiver `(c *Counter)` can mutate the original. **Rule of
  thumb:** if a method mutates the receiver, or the struct is large, use a pointer
  receiver. Be consistent per type.
- **Embedding**: putting a type inside another *without a field name* promotes its
  fields and methods. This is composition, not inheritance.

## Your task

Implement the methods in `shapes.go`. Pay attention to which receivers are pointers —
the test for `Counter` will fail if you use a value receiver, because the increment
won't persist.

```
go test ./exercises/02-structs-methods/
```

## Hints

- `Rectangle.Area` and `.Perimeter` are read-only → value receivers (already set up).
- `Counter.Inc` must mutate → pointer receiver (already set up; implement the body).
- `Labeled` embeds `Counter`. Because of embedding, a `Labeled` value can call
  `.Inc()` directly — the method is promoted. You don't write `Inc` again.
