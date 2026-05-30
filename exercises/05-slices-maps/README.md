# 05 — Slices & maps: mechanics and the aliasing footgun

Slices and maps are Go's workhorse collections. Understanding how they behave —
especially the *sharp edges* — separates beginners from people who don't ship bugs.

## Concepts in play

- **Slice header**: a slice is `{pointer, len, cap}`. It's a *view* into a backing
  array. Copying a slice copies the header, not the data — both views share the array.
- **`append`**: grows the slice; when capacity is exceeded it allocates a *new*
  backing array and copies. This is why `append` returns a value you must reassign.
- **The aliasing footgun**: a sub-slice `s[1:3]` shares the backing array with `s`.
  Writing through one can clobber the other. `Reverse` in place must respect this.
- **Maps**: `map[K]V`, the comma-ok read `v, ok := m[k]`, deletion with `delete`,
  iteration order is **randomized** by design, and maps are **not** safe for
  concurrent writes.

## Your task

In `collections.go`:

1. `Reverse` — reverse a slice **in place** (no new allocation).
2. `Filter` — return a new slice of ints passing a predicate.
3. `WordCount` — count word frequencies into a `map[string]int`.
4. `MergeCounts` — merge two count maps into a new one.

```
go test ./exercises/05-slices-maps/
```

## Hints

- In-place reverse: swap `s[i]` and `s[j]` walking inward. `a, b = b, a` swaps in Go.
- For `WordCount`, split on whitespace with `strings.Fields`.
- Reading a missing map key returns the zero value (`0` for int) — so
  `m[w]++` works even on the first occurrence. No need to check existence first.
