# 10 — io pipelines: Reader/Writer composition

`io.Reader` and `io.Writer` are the two most important interfaces in Go. Master them
and the whole standard library composes: files, network sockets, buffers, compressors,
and hashers all plug together. This is the conceptual core of the capstone's network
code.

## Concepts in play

- **`io.Reader`**: `Read(p []byte) (n int, err error)` — fills `p`, returns how many
  bytes and possibly `io.EOF`. Streaming, not "load it all".
- **`io.Writer`**: `Write(p []byte) (n int, err error)`.
- **Composition**: `io.Copy(dst, src)` streams everything; `io.MultiWriter` fans out;
  `io.TeeReader` splits a read stream; `strings.NewReader` / `bytes.Buffer` adapt
  in-memory data to the interfaces.
- **Wrapping a Reader (the decorator pattern)**: build a `Reader` that wraps another
  `Reader` and transforms bytes as they flow through — exactly how `gzip.Reader`,
  `bufio.Reader`, and cipher streams work.
- **`io.EOF` discipline**: a correct `Read` returns data *and* may signal EOF; you
  process `n` bytes first, then check `err`.

## Your task

In `pipe.go`:

1. `CountBytes` — stream a reader to completion and return the byte count (no full
   buffering; use a fixed buffer or `io.Copy` to `io.Discard`).
2. `UpperReader` — a `Reader` that wraps another `Reader` and upper-cases ASCII
   letters as they stream through.
3. `CopyTo Two` (`Tee`) — copy from a reader to two writers at once.

```
go test ./exercises/10-io-pipelines/
```

## Hints

- For `CountBytes`, `io.Copy(io.Discard, r)` returns the number of bytes copied — one
  line. (Or write the read-loop by hand to feel it.)
- `UpperReader.Read`: read into `p` from the underlying reader, then upper-case the
  `n` bytes you got *before* returning. `bytes.ToUpper` works on the `p[:n]` slice
  region. Return the same `n` and `err` the underlying read gave you.
- For `Tee`, `io.MultiWriter(w1, w2)` makes one writer that writes to both; then
  `io.Copy` into it.
