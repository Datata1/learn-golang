# 12 — TCP server: net, bufio, goroutine-per-connection

The capstone on-ramp. You'll build a tiny line-based TCP server using the classic Go
model: an accept loop that spawns **one goroutine per connection**. This is the exact
skeleton you grow into `kvd` in the roadmap.

## Concepts in play

- **`net.Listener` / `net.Conn`**: `ln.Accept()` blocks until a client connects and
  returns a `net.Conn` (which is an `io.ReadWriteCloser`).
- **Goroutine-per-connection**: `go handleConn(conn)` — thanks to the runtime's
  **netpoller**, a goroutine blocked on `conn.Read` parks without tying up an OS
  thread, so this scales to thousands of connections.
- **`bufio.Scanner` / `bufio.Reader`**: read the stream a line at a time instead of
  fiddling with raw byte buffers.
- **A line protocol**: simple text commands terminated by `\n`. (The capstone upgrades
  this to a length-prefixed *binary* protocol — same shape, tighter wire format.)
- **Connection lifecycle**: `defer conn.Close()`, loop until the client hangs up
  (`io.EOF` / scanner ends).
- **Clean shutdown**: closing the listener makes `Accept` return an error; the accept
  loop should exit instead of spinning.

## The protocol you implement

Each request is one line. Responses are one line each:

| Client sends | Server replies |
|--------------|----------------|
| `PING`       | `PONG`         |
| `ECHO hello world` | `hello world` |
| `UPPER hello` | `HELLO`       |
| anything else | `ERR unknown command` |

## Your task

In `server.go`:

1. `Serve(ln net.Listener) error` — accept loop; one goroutine per conn; return when
   the listener is closed.
2. `handleConn(conn net.Conn)` — read lines, dispatch via `handleLine`, write replies.
3. `handleLine(line string) string` — pure function mapping a request line to a reply
   line (this is unit-testable without any network — write/run that first).

```
go test -race ./exercises/12-tcp-server/
```

## Hints

- Start with `handleLine` — it's pure and the test `TestHandleLine` covers it. Use
  `strings.SplitN(line, " ", 2)` to separate the command from its argument.
- `handleConn`: `defer conn.Close()`, then
  `scanner := bufio.NewScanner(conn)`; `for scanner.Scan() { reply := handleLine(scanner.Text()); fmt.Fprintln(conn, reply) }`.
- `Serve`: `for { conn, err := ln.Accept(); if err != nil { return err }; go handleConn(conn) }`.
- The integration test starts the server on `127.0.0.1:0` (OS picks a free port),
  dials it, and exchanges a few commands. Run with `-race`.
