# 07 — Goroutines & channels: CSP concurrency

Go's concurrency model is CSP: independent **goroutines** that communicate over
**channels**. "Don't communicate by sharing memory; share memory by communicating."

## Concepts in play

- **Goroutines**: `go f()` starts a concurrent, cheap (few-KB stack) goroutine.
- **Channels**: `ch := make(chan int)` (unbuffered) vs `make(chan int, 8)` (buffered).
  Send `ch <- v`, receive `v := <-ch`. Unbuffered = synchronous handoff (rendezvous).
- **Closing**: `close(ch)` signals "no more values". `for v := range ch` drains until
  closed. Receiving from a closed channel yields the zero value with `ok == false`.
  *Only the sender closes*, never the receiver.
- **`select`**: wait on multiple channel ops; first ready one wins. With `default` it's
  non-blocking.
- **Worker pool / fan-out, fan-in**: dispatch jobs to N workers via one channel,
  collect results via another.

## Your task

In `concurrency.go`:

1. `Generator` — send 1..n on a channel, then close it.
2. `SquareWorkers` — fan out: read jobs, square them with `workers` goroutines, return
   results (order doesn't matter; the test sorts).
3. `FirstResponse` — use `select` to return whichever of two channels produces first.

```
go test -race ./exercises/07-goroutines-channels/
```

**Always run this package with `-race`.** Concurrency bugs hide without it.

## Hints

- A common pattern: a `sync.WaitGroup` to know when all workers are done, then a
  separate goroutine that `close`s the results channel after `wg.Wait()`. This lets
  the caller `range` over results cleanly.
- Don't close a channel from multiple goroutines — that panics. Close once.
- `Generator` should run the sending in a goroutine and return the channel
  immediately, so the caller can range over it.
