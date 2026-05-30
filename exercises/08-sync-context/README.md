# 08 — sync & context: safe shared state and cancellation

The capstone-level concurrency skills: protecting shared state with `sync`, and
propagating cancellation/timeouts with `context.Context`.

## Concepts in play

- **`sync.Mutex`**: `mu.Lock()` / `defer mu.Unlock()` around access to shared state.
  The race detector will catch you if you forget.
- **`sync.WaitGroup`**: `wg.Add(n)`, `wg.Done()` (usually `defer`red), `wg.Wait()`.
- **`context.Context`**: carries cancellation across API boundaries. `ctx.Done()` is a
  channel that closes when the context is cancelled or times out; `ctx.Err()` says why.
  The rule: `ctx` is the first parameter, named `ctx`, never stored in a struct.
- **Leak-free goroutines**: a goroutine blocked forever on a channel is a leak. Use
  `select { case <-ctx.Done(): return ... }` to make blocking ops cancellable.

## Your task

In `safe.go`:

1. `SafeCounter` — a counter safe for concurrent `Inc` from many goroutines.
2. `SumConcurrent` — sum a slice using N goroutines, combining results safely.
3. `WaitOrCancel` — block until a value arrives on `ch` OR `ctx` is cancelled,
   returning the appropriate result.

```
go test -race ./exercises/08-sync-context/
```

The `-race` flag is the whole point of this exercise. Code that passes without it but
fails with it is *broken*.

## Hints

- `SafeCounter` wraps an int with a `sync.Mutex`. Lock around both `Inc` and `Value`.
- For `SumConcurrent`, give each goroutine a chunk, have it send its partial sum on a
  channel (or use a mutex to add to a shared total). A `WaitGroup` tells you when all
  are done.
- `WaitOrCancel`: `select { case v := <-ch: return v, nil; case <-ctx.Done(): return
  0, ctx.Err() }`.
