# 11 — Benchmarking & pprof: measure, then optimize

You cannot optimize what you don't measure. This exercise teaches Go's built-in
benchmarking and profiling — the skills that separate "I think it's faster" from "here
are the numbers." This is Phase 6 of the capstone in miniature.

## Concepts in play

- **Benchmarks**: functions `func BenchmarkX(b *testing.B)` that loop `b.N` times. Run
  with `go test -bench`. Read `ns/op` (time), `B/op` (bytes allocated), `allocs/op`
  (allocation count).
- **`b.ReportAllocs()`**: makes the benchmark report allocations — your key signal for
  reducing GC pressure.
- **`b.ResetTimer()`**: exclude expensive setup from the measurement.
- **Allocation reduction**: the classic example is building a string. Naive `+=` in a
  loop reallocates every iteration (O(n²) copying); `strings.Builder` with
  `Grow(n)` preallocates and is near-zero-alloc. You'll implement both and *prove the
  difference with a benchmark*.
- **pprof** (read-along, no test): `go test -bench . -cpuprofile cpu.out -memprofile
  mem.out` then `go tool pprof mem.out`. In a real server you'd expose
  `net/http/pprof`.

## Your task

In `bench.go`, implement two versions of the same function:

1. `ConcatNaive` — join strings with `+=` in a loop (intentionally wasteful).
2. `ConcatBuilder` — join with `strings.Builder` + `Grow`, targeting **few
   allocations**.

Both must produce identical output (a correctness test enforces this). Then run the
benchmarks and *see* the gap.

```
go test ./exercises/11-benchmarking-pprof/                 # correctness
go test -bench . -benchmem ./exercises/11-benchmarking-pprof/   # the numbers
```

## What to look for

Compare the `allocs/op` and `B/op` columns between `BenchmarkConcatNaive` and
`BenchmarkConcatBuilder`. The Builder version should show *dramatically* fewer
allocations. Write the numbers in your `LEARNINGS.md` — quantifying a win is the
senior habit.

## Hints

- `strings.Builder`: `var b strings.Builder; b.Grow(total); b.WriteString(s);
  return b.String()`. Precompute total length for `Grow`.
- Try profiling: `go test -bench BenchmarkConcatNaive -memprofile mem.out
  ./exercises/11-benchmarking-pprof/` then `go tool pprof -top mem.out`.
