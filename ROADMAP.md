# Go Mastery Roadmap — The Capstone: `kvd`

> A hands-on path from competent to senior-level Go, built around **one** system you grow over eight phases.
> Target Go version: **1.26+**. Everything here uses the standard library first; reach for third-party deps only where noted.

---

## The Capstone System: `kvd` — a distributed, persistent, concurrent key-value store

You will build **one program** that, by the end, is a sharded in-memory key-value store with:

- a custom length-prefixed **binary wire protocol** over raw TCP,
- **lock-sharded** concurrent storage with TTL expiry,
- graceful lifecycle management via `context.Context`,
- **durability** (write-ahead log + snapshotting),
- full **observability** (pprof, benchmarks, traces, structured logs, metrics),
- and finally **replication** across nodes (leader → follower log shipping).

This is the right capstone because it forces you through *all four learning vectors* under load: the type system models commands/values, the runtime internals show up the moment you handle thousands of connections, CSP concurrency is the whole game, and you cannot tune it without profiling.

Think mini-Redis, but the goal is not feature parity — it's understanding *what happens under the hood* at every layer.

### Architecture you're aiming for (end state)

```
                 ┌────────────────────────────────────────────┐
   clients ─TCP─▶ │  Listener ─▶ per-conn goroutine             │
                 │     │            │                           │
                 │     │       protocol codec (encode/decode)   │
                 │     ▼            ▼                            │
                 │  command dispatch ─▶ sharded Store (N shards)│
                 │                         │                    │
                 │                    ┌────┴─────┐              │
                 │                    │  WAL     │  snapshot    │
                 │                    └────┬─────┘              │
                 │                         ▼                    │
                 │                 replication stream ─────────────▶ followers
                 │                                              │
                 │  pprof :6060   metrics   slog                │
                 └────────────────────────────────────────────┘
```

### Suggested repo layout (build it up gradually — don't scaffold all of this on day one)

```
kvd/
  go.mod
  cmd/kvd/main.go            # entrypoint, flag parsing, wiring
  internal/store/            # the data engine (Phase 1, 3)
  internal/protocol/         # wire codec (Phase 2)
  internal/server/           # TCP server, conn lifecycle (Phase 2, 4)
  internal/wal/              # write-ahead log + snapshots (Phase 5)
  internal/repl/             # replication (Phase 7)
  internal/observ/           # logging, metrics, pprof wiring (Phase 6)
  pkg/client/                # a Go client library for your protocol
```

---

## How to use this roadmap

- Each phase has four sections matching your learning vectors: **Phase Goal**, **Go Deep-Dive** (theory to study *while* building), **Hands-On Implementation**, and **Review Criteria** (objective bars your code must clear before moving on).
- **Do not skip the Review Criteria.** They are the difference between "it works" and "senior-level." Most are mechanically checkable (`go vet`, `go test -race`, benchmark numbers, alloc counts).
- Write tests as you go, not at the end. Table-driven tests are the idiom; learn them in Phase 1 and never stop.
- Keep a `LEARNINGS.md` where you write, in your own words, the answer to each Deep-Dive question. If you can't explain it, you haven't learned it.

---

## Phase 0 — Tooling & the Go mental model (½–1 day)

**Phase Goal:** Set up a frictionless dev loop and internalize how Go projects are structured and built.

**Go Deep-Dive:**
- The build model: packages, the `internal/` visibility rule, `go.mod`/modules, how imports resolve.
- The toolchain as your daily drivers: `go build`, `go test`, `go vet`, `gofmt`/`go fmt`, `go doc`, `go env`.
- Read the [Go Proverbs](https://go-proverbs.github.io/) and [Effective Go](https://go.dev/doc/effective_go). You'll re-read these — that's expected.

**Hands-On Implementation:**
- `go mod init kvd`.
- Install: `staticcheck` (`go install honnef.co/go/tools/cmd/staticcheck@latest`) and `golangci-lint`.
- Write a trivial `cmd/kvd/main.go` that parses a `-addr` flag with the `flag` package and prints it. Confirm `go build ./...` and `go vet ./...` are clean.
- Set up your editor with `gopls` (format-on-save, organize-imports-on-save).

**Review Criteria:**
- `gofmt -l .` produces **no output** (everything formatted). This is non-negotiable forever.
- `go vet ./...` and `staticcheck ./...` are clean.
- You can explain why `internal/` exists and what it prevents.

---

## Phase 1 — The data engine: idiomatic types, interfaces, generics, errors

**Phase Goal:** Build the in-memory store as a clean, well-typed Go package — *before* any networking. This is where you forge your idiomatic-Go instincts.

**Go Deep-Dive:**
- **Composition over inheritance:** Go has no classes/inheritance. Study struct embedding and why "has-a" beats "is-a."
- **Interfaces & implicit satisfaction:** interfaces are satisfied structurally, not declared. Study *why small interfaces win* (`io.Reader` is one method). "Accept interfaces, return structs."
- **Errors as values:** `error` is just an interface. Study sentinel errors (`errors.New`), wrapping with `%w`, and `errors.Is` / `errors.As`. Understand when **not** to use `panic` (only for programmer errors / unrecoverable invariant violations).
- **Generics:** type parameters, `any`, `comparable`, and writing your own constraint interfaces. Study *when generics are appropriate* vs. interfaces (Go Proverb: "A little copying is better than a little dependency" — generics are not always the answer).
- **Slices & maps under the hood:** slice header (ptr/len/cap), how `append` grows and reallocates, the aliasing footgun (sub-slices share backing arrays), and map internals (no address-of-element, randomized iteration order, no concurrent access).

**Hands-On Implementation:**
- Define a `Value` type that can hold bytes (and later, expiry). Define a `Store` interface: `Get`, `Set`, `Delete`, `Expire`, `Len`.
- Implement a single-threaded `mapStore` backed by `map[string]Value`. **No locking yet** — that's deliberate, you'll feel the pain in Phase 3.
- Implement TTL: store an expiry timestamp; expire lazily on read (and design for active expiry later).
- Define your domain errors: `ErrKeyNotFound`, `ErrExpired`. Make them work with `errors.Is`.
- Write a generic helper or two where it genuinely pays off (e.g., a `MapKeys[K comparable, V any](m map[K]V) []K`), to *feel* where generics help and where they're overkill.
- Write **table-driven tests** for every method. Learn `t.Run`, subtests, and `t.Helper()`.

**Review Criteria:**
- Every exported symbol has a doc comment starting with the symbol name.
- Errors are wrapped, never stringly-compared; tests use `errors.Is`.
- Your `Store` is an **interface** with a concrete implementation; `main`/tests depend on the interface.
- No data races *yet* because there's no concurrency — but write a comment noting "this map is not safe for concurrent use." (Senior habit: document the contract.)
- `go test ./internal/store/` passes; coverage of the package logic is meaningful (`go test -cover`).

---

## Phase 2 — Custom TCP server & binary wire protocol

**Phase Goal:** Expose the store over the network with a custom length-prefixed binary protocol. One goroutine per connection (the classic Go server model).

**Go Deep-Dive:**
- **`net` package:** `net.Listen`, `net.Conn`, the accept loop. How a TCP listener works.
- **The netpoller:** *This is a key internals topic.* When a goroutine blocks on `conn.Read`, the Go runtime does **not** block an OS thread — it parks the goroutine and registers the fd with the netpoller (epoll on Linux). Study how this makes "one goroutine per connection" scale to tens of thousands of connections. Read about how `M`s (OS threads) are freed during blocked I/O.
- **`io` & `bufio`:** `io.Reader`/`io.Writer`, `io.ReadFull`, why you buffer with `bufio.Reader`/`bufio.Writer`, and `io.EOF` semantics.
- **`encoding/binary`:** fixed-size encoding, `binary.BigEndian`, byte order. Designing a framed protocol: `[length uint32][opcode byte][payload...]`.
- **`bytes.Buffer`** vs. writing directly; `bufio` flushing discipline.

**Hands-On Implementation:**
- Design a binary protocol in `internal/protocol`: a request frame (opcode + args) and a response frame (status + payload). Use length-prefixing so you never guess message boundaries.
- Implement `Encode(w io.Writer, ...)` and `Decode(r io.Reader) (..., error)`. Test the codec in isolation with `bytes.Buffer` — no network needed.
- Implement `internal/server`: accept loop, spawn a goroutine per conn, read a frame, dispatch to the `Store`, write a response. Loop until EOF.
- Write `pkg/client`: a Go client that speaks your protocol, so you can test end-to-end and dogfood the API.
- Handle partial reads correctly with `io.ReadFull`. Handle malformed frames without crashing the server.

**Review Criteria:**
- The codec round-trips: `Decode(Encode(x)) == x` for fuzzed inputs. **Write a fuzz test** (`go test -fuzz`).
- A malformed/oversized frame returns an error and closes *that* connection — it never panics the server.
- `bufio.Writer` is flushed exactly when it must be; no response is left buffered.
- `go test -race ./...` is clean even though true concurrency is minimal here.
- Connection read/write deadlines are at least stubbed (you'll harden in Phase 4).

---

## Phase 3 — Concurrency: making the store safe and fast under load

**Phase Goal:** Make the store correct under thousands of concurrent connections, then make it *fast* via lock sharding. This is the heart of the project.

**Go Deep-Dive:**
- **The race detector & the memory model:** what a data race actually is, why `go test -race` is mandatory, and the Go memory model's happens-before guarantees.
- **`sync` primitives:** `Mutex` vs `RWMutex` (and when RWMutex is *slower* due to cache-line contention), `WaitGroup`, `Once`, and **`sync.Pool`** for reducing allocations on hot paths.
- **`sync/atomic`:** atomic counters and `atomic.Value`/`atomic.Pointer[T]`; when a single atomic beats a mutex.
- **Lock sharding:** why one global mutex serializes everything; partition keys across N shards (`hash(key) % N`) each with its own mutex to scale write throughput.
- **CSP & channels** (introduce here, master in Phase 4): goroutines, buffered vs. unbuffered channels, `close` semantics, the "don't communicate by sharing memory; share memory by communicating" proverb — and crucially, *when a mutex is actually the right tool instead of a channel.*
- **The GMP scheduler:** Goroutines (G), OS threads/Machines (M), logical Processors (P), `GOMAXPROCS`, run queues, and **work-stealing**. Understand why goroutines are cheap (~few KB stacks that grow) vs. OS threads.
- **Stack vs. heap & escape analysis:** where variables live, why returning a pointer to a local can force a heap allocation, and how to read `go build -gcflags='-m'`.

**Hands-On Implementation:**
- First, make `mapStore` safe with a single `sync.RWMutex`. Write a concurrent test that hammers it from many goroutines and **run with `-race`** to prove the unsynchronized version was broken.
- Then refactor to a **sharded store**: `N` shards, each `map + RWMutex`. Key → shard via FNV hash. Benchmark single-lock vs. sharded under concurrent load.
- Add an **active TTL expiry** goroutine: a background goroutine that periodically sweeps shards for expired keys. Coordinate its shutdown with a channel (full lifecycle comes in Phase 4).
- Add atomic metrics counters (ops/sec, hits/misses) using `sync/atomic`.
- Use `go build -gcflags='-m'` on your hot path and identify at least one allocation that escapes to the heap; understand *why*.

**Review Criteria:**
- `go test -race ./...` clean under a **concurrent** stress test (spawn ≥1000 goroutines).
- A benchmark (`go test -bench`) demonstrates the sharded store out-scales the single-mutex store as `GOMAXPROCS`/concurrency rises. Save the numbers in `LEARNINGS.md`.
- No goroutine leaks: the expiry goroutine exits cleanly when signaled (verify with `runtime.NumGoroutine()` before/after in a test).
- You can explain, in writing, the GMP model and what the netpoller does for your blocked-on-Read connection goroutines.
- You can point to one heap escape in your code and explain the escape-analysis reasoning.

---

## Phase 4 — Lifecycle: `context`, graceful shutdown, deadlines, backpressure

**Phase Goal:** Make the server production-grade in its lifecycle: cancellation, timeouts, graceful shutdown, and bounded resource use.

**Go Deep-Dive:**
- **`context.Context`:** cancellation propagation, `WithCancel`, `WithTimeout`, `WithDeadline`, and the rules (`ctx` is the first arg, never store it in a struct, always call `cancel`). Understand `ctx.Done()` as a channel and `ctx.Err()`.
- **`select`:** multi-way channel ops, `default` for non-blocking, and the timeout pattern (`select { case <-ctx.Done(): ... case v := <-ch: ... }`).
- **Signal handling:** `signal.NotifyContext` to turn SIGINT/SIGTERM into context cancellation.
- **Graceful shutdown patterns:** stop accepting, drain in-flight connections, flush buffers, with a hard deadline.
- **Backpressure & bounded concurrency:** semaphore via buffered channel; why unbounded goroutine spawning is a footgun.
- **Connection deadlines:** `SetReadDeadline`/`SetWriteDeadline` to kill slow/idle clients.

**Hands-On Implementation:**
- Thread a `context.Context` from `main` through the server and into request handling. Wire `signal.NotifyContext` so Ctrl-C triggers graceful shutdown.
- Implement graceful shutdown: stop the accept loop, wait for in-flight connections via a `sync.WaitGroup`, with a `context.WithTimeout` hard cap; then flush/close.
- Add idle and read/write deadlines to connections.
- Add a bounded-concurrency semaphore (buffered channel) limiting max concurrent connections; reject or queue beyond the limit.
- Per-request timeouts: a slow command respects `ctx` cancellation.

**Review Criteria:**
- Ctrl-C drains cleanly: in-flight requests complete (or time out), nothing is corrupted, the process exits 0.
- **Zero goroutine leaks** after shutdown (assert `runtime.NumGoroutine()` returns to baseline in a test).
- `context` is passed as the first parameter everywhere, never embedded in structs, and every `cancel` is called (a `go vet` / `lostcancel` check passes).
- A slow client hitting a deadline is disconnected without affecting others.
- `go test -race ./...` still clean.

---

## Phase 5 — Durability: write-ahead log + snapshots

**Phase Goal:** Survive restarts. Add a write-ahead log (WAL) for crash recovery and periodic snapshots for fast startup. This is where I/O correctness and `io` interfaces get serious.

**Go Deep-Dive:**
- **Durability semantics:** the OS page cache vs. disk; why `file.Write` isn't durable until `file.Sync()` (fsync). The latency/throughput trade-off of fsync-per-write vs. group commit.
- **WAL design:** append-only log of mutations, replay on startup, checksums (`hash/crc32`) to detect torn writes.
- **Snapshotting & log compaction:** periodically dump full state, truncate the WAL; the write-to-temp-then-`os.Rename` atomic-replace trick.
- **`io` composition:** `io.Reader`/`Writer` chaining, `bufio` for batching log writes, `encoding/gob` or your own binary encoding for records.
- **Recovery ordering:** load latest snapshot, then replay WAL entries after it.

**Hands-On Implementation:**
- `internal/wal`: append each mutating command (Set/Delete/Expire) to a length-prefixed, CRC-checksummed log file. Buffer writes; `Sync()` on a configurable policy (every write / every N ms).
- On startup: replay the WAL into the store. Make replay idempotent.
- Implement snapshotting: serialize the full store to a temp file, fsync, atomically `os.Rename` into place, then truncate/rotate the WAL.
- Make the durability policy configurable via flags and benchmark throughput at different fsync policies.
- Test crash recovery: write data, kill (don't gracefully stop) the process, restart, assert data is intact up to the last synced write.

**Review Criteria:**
- Kill -9 mid-run, restart, and committed data is recovered with no corruption (write an integration test that simulates this).
- A truncated/corrupt final WAL record is detected via CRC and handled gracefully (drop the partial tail, don't crash).
- Snapshot installation is atomic — an interrupted snapshot never leaves a half-written file in place.
- Benchmarks quantify the fsync-policy throughput trade-off; numbers recorded.
- `go test -race ./...` clean, including the WAL writer under concurrent mutations.

---

## Phase 6 — Performance & observability: profile, benchmark, trace, instrument

**Phase Goal:** Turn "it works" into "I can prove how it behaves and where the time/memory goes." This is the most senior-distinguishing phase.

**Go Deep-Dive:**
- **Benchmarks:** `testing.B`, `b.ResetTimer`, `b.ReportAllocs`, `b.RunParallel`, and reading `ns/op`, `B/op`, `allocs/op`. Use `benchstat` to compare runs statistically.
- **`pprof`:** CPU profiles, heap profiles, goroutine/block/mutex profiles. Expose `net/http/pprof` on a debug port; collect and read profiles with `go tool pprof` (flame graphs, `top`, `list`).
- **Execution tracer:** `go tool trace` to see scheduler behavior, goroutine blocking, GC pauses, and netpoller activity in your running server.
- **The Garbage Collector:** tri-color **concurrent mark-and-sweep**, write barriers, `GOGC`, the GC pacer, and how reducing allocations reduces GC pressure and tail latency. `GOMEMLIMIT`.
- **Allocation reduction:** `sync.Pool` for reusable buffers, preallocating slices with known capacity, avoiding `[]byte`↔`string` copies, and keeping hot-path values on the stack.
- **Structured logging, metrics, tracing:** `log/slog` for structured logs; expose counters/histograms (Prometheus client or hand-rolled); the concept of distributed tracing (OpenTelemetry) even if you only stub it.

**Hands-On Implementation:**
- Add `internal/observ`: wire `net/http/pprof` on a `-debug-addr`, structured `slog` logging with levels, and operational metrics (ops, latency histogram, connections, hit ratio).
- Write benchmarks for the hot path (decode → dispatch → store op → encode). Capture a baseline with `benchstat`.
- Profile under load: generate traffic with your `pkg/client`, capture a CPU profile and a heap profile, and **find a real bottleneck**.
- Optimize the hot path to **near-zero allocations**: use `sync.Pool` for read/write buffers, reuse byte slices, avoid unnecessary string conversions. Re-benchmark and prove the improvement with `benchstat`.
- Capture a `go tool trace` and identify GC pauses and any scheduler latency; tune `GOGC`/`GOMEMLIMIT` and observe the effect.

**Review Criteria:**
- The critical request path is **zero-allocation** (or as close as provably possible): `allocs/op == 0` for the encode/decode/dispatch hot loop, verified by a benchmark with `b.ReportAllocs()`.
- A `benchstat` before/after table documents a real, statistically significant optimization you made.
- You can open a flame graph and explain where CPU goes; you can read a heap profile and name your biggest allocator.
- `slog` output is structured (key/value), level-controlled, and contains no `fmt.Println` debug leftovers.
- You can explain the tri-color GC and how your allocation reductions lowered GC frequency, citing your own trace/metrics.

---

## Phase 7 — Distribution: replication across nodes

**Phase Goal:** Go from single-node to a small distributed system: a leader replicates its write log to followers. This exercises everything at once and is where senior systems thinking lives.

**Go Deep-Dive:**
- **Replication models:** leader/follower (primary/replica) log shipping; sync vs. async replication and the consistency/latency trade-off.
- **Reusing your WAL as a replication stream:** followers consume the leader's mutation log — the WAL *is* the replication primitive. Study log offsets and catch-up.
- **Failure & correctness concepts:** at-least-once vs. exactly-once delivery, idempotency (you built idempotent replay in Phase 5 — it pays off now), split-brain, and *why consensus (Raft) exists*. You don't have to implement Raft, but study its core ideas (leader election, log matching, commit index) and articulate what your simpler design sacrifices.
- **Network robustness:** reconnection with backoff, heartbeats, detecting a dead peer.
- (Optional stretch) **gRPC:** define the replication RPC in protobuf and compare the ergonomics/perf to your hand-rolled TCP protocol.

**Hands-On Implementation:**
- `internal/repl`: a leader streams committed WAL entries to connected followers over your protocol (or gRPC as a stretch). Followers apply entries idempotently to their store.
- A follower that connects late or reconnects catches up from a log offset.
- Add a read-only mode for followers; reject writes on followers.
- Heartbeats + reconnect-with-backoff so a follower survives a transient leader restart.
- Write an integration test: start leader + 2 followers in-process, write to leader, assert followers converge.

**Review Criteria:**
- Followers converge to the leader's state in your integration test, including after a simulated disconnect/reconnect.
- Replication apply is idempotent — replaying an entry twice does not corrupt state.
- A killed-and-restarted follower catches up from where it left off, no full resync needed (or a documented, deliberate full-resync fallback).
- `go test -race ./...` clean across the multi-node test.
- You can write a paragraph on exactly what consistency guarantee your system provides and where it would lose data — *honest about the trade-offs* is the senior signal.

---

## Phase 8 — Hardening & senior polish (ongoing)

**Phase Goal:** Make it something you'd defend in a senior systems interview.

**Go Deep-Dive / Tasks:**
- **Fuzzing** the protocol decoder and WAL reader (`go test -fuzz`) to find panics on adversarial input.
- **Continuous race + leak testing** in CI (GitHub Actions: `go test -race`, `staticcheck`, `golangci-lint`, `gofmt -l`).
- **Goroutine leak detection** in tests (e.g., `go.uber.org/goleak`).
- **API & errors review:** is every exported surface minimal and documented? Are interfaces small? Do errors carry enough context?
- **Load testing:** push it to its limits; document throughput, p99 latency, and the failure mode under overload.
- **Write a design doc / README** explaining the architecture, the trade-offs, and the runtime concepts you exploited. Teaching it back is the final test of mastery.

**Review Criteria:**
- CI is green on race, vet, staticcheck, lint, and format for every commit.
- Fuzzers run for minutes without finding a panic.
- A README/design doc exists that a senior engineer could read and understand the system from.
- You can give a 10-minute whiteboard talk on: the netpoller, the GMP scheduler, the GC, escape analysis, and your replication consistency model — using your own code as the example.

---

## Cross-cutting habits to build from day one

- **`go test -race` is not optional** — run it constantly, not just at the end.
- **`gofmt` always; `go vet` + `staticcheck` before every commit.**
- **Table-driven tests** are the default test shape in Go.
- **Accept interfaces, return structs.** Keep interfaces small and defined at the consumer.
- **Errors are values** — wrap with `%w`, inspect with `errors.Is`/`As`, reserve `panic` for truly unrecoverable invariant violations.
- **Document the concurrency contract** of every type ("safe for concurrent use" or not).
- **Profile before optimizing.** "Make it correct, make it clear, then make it fast" — and prove the fast with `benchstat`.

## Core references (read alongside, not all upfront)

- *Effective Go* and the *Go Memory Model* (go.dev/ref/mem) — official.
- *The Go Programming Language* (Donovan & Kernighan) — the book.
- *Concurrency in Go* (Katherine Cox-Buday) — for Phase 3–4.
- Dave Cheney's blog (practical idioms, performance, error handling).
- The Go blog posts on the scheduler, the GC, and `pprof`.
- The standard library source itself — reading `net`, `bufio`, `sync` is some of the best Go you can study.

---

*Build `kvd` one phase at a time. Don't rush to the next phase until its Review Criteria are green. The depth is the point.*
