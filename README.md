# Learn Go — Interactive Exercises

This is a **hands-on, test-driven** Go course. You learn by writing real Go: every
exercise gives you stub functions to implement and a test suite that **fails until
your code is correct**. No passive reading — you make the tests pass.

It maps onto the capstone roadmap in [ROADMAP.md](ROADMAP.md): these exercises build
the foundational skills; the roadmap is the big project you graduate to.

## The workflow (this is the whole loop)

1. Pick the next exercise folder, e.g. `exercises/01-basics`.
2. Read its `README.md` — it explains the concept and your task.
3. Open the `*.go` file. The functions are stubbed with `panic("TODO: ...")`.
4. Run the tests and watch them fail:
   ```
   go test ./exercises/01-basics/
   ```
5. Implement one function. Re-run the tests. Repeat until **PASS**.
6. Before moving on, run the race detector and vet:
   ```
   go test -race ./exercises/01-basics/
   go vet ./exercises/01-basics/
   gofmt -l exercises/01-basics/      # should print nothing
   ```
7. Next folder. Don't skip ahead — each builds on the last.

### Handy commands

```
go test ./...                 # run every exercise's tests
go test -v ./exercises/03-interfaces/   # verbose: see each subtest
go test -run TestSum ./exercises/01-basics/   # run one test
go test -bench . ./exercises/06-generics/     # run benchmarks (later exercises)
go doc fmt.Println            # read stdlib docs from the terminal
```

When a whole package's tests pass with `-race` clean and `gofmt` happy, you've earned
the next one.

## The exercises

| # | Folder | You'll learn |
|---|--------|--------------|
| 01 | `01-basics` | functions, control flow, loops, multiple return values |
| 02 | `02-structs-methods` | structs, value vs pointer receivers, embedding |
| 03 | `03-interfaces` | implicit interface satisfaction, small interfaces, `io.Writer` |
| 04 | `04-errors` | errors as values, wrapping, `errors.Is`/`As`, custom error types |
| 05 | `05-slices-maps` | slice mechanics, `append`, maps, the aliasing footgun |
| 06 | `06-generics` | type parameters, constraints, generic `Map`/`Filter`/`Reduce` |
| 07 | `07-goroutines-channels` | goroutines, channels, `select`, worker pools, fan-in/out |
| 08 | `08-sync-context` | `sync.Mutex`/`WaitGroup`, `context` cancellation, leak-free goroutines |
| 09 | `09-json-encoding` | struct tags, marshal/unmarshal, custom `MarshalJSON` |
| 10 | `10-io-pipelines` | `io.Reader`/`Writer` composition, decorator readers, `io.Copy` |
| 11 | `11-benchmarking-pprof` | `testing.B`, `allocs/op`, allocation reduction, pprof |
| 12 | `12-tcp-server` | `net` accept loop, goroutine-per-conn, `bufio`, line protocol → bridges to the `kvd` capstone |

## How to read a failing test

Go's test output tells you exactly what went wrong. Example:

```
--- FAIL: TestSum (0.00s)
    basics_test.go:14: Sum(2, 3) = 0; want 5
```

That says: in `basics_test.go` line 14, your `Sum(2,3)` returned `0` but the test
expected `5`. Go fix `Sum`. (Right now it returns 0 because it `panic`s — once you
replace the panic with real code, you'll see real values.)

## Rules to build senior instincts from day one

- `gofmt` always (set format-on-save in your editor).
- `go test -race` is not optional once you hit concurrency (exercise 07+).
- Read the stdlib docs with `go doc` instead of guessing.
- When stuck, read the *test* — it's the spec for what your function must do.
