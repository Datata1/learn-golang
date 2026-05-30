// Package tcpserver implements a tiny line-based TCP server: the capstone skeleton.
package tcpserver

import "net"

// Serve accepts connections on ln and handles each in its own goroutine. It
// blocks until ln is closed, then returns the error Accept reports.
func Serve(ln net.Listener) error {
	panic("TODO: implement the accept loop (go handleConn per connection)")
}

// handleConn reads newline-terminated request lines from conn, computes a reply
// with handleLine, and writes each reply back (also newline-terminated). It runs
// until the client disconnects, then closes conn.
func handleConn(conn net.Conn) {
	panic("TODO: implement handleConn with bufio.Scanner + fmt.Fprintln")
}

// handleLine maps a single request line to a single reply line. Pure function —
// no I/O — so it's trivially unit-testable.
//
//	"PING"             -> "PONG"
//	"ECHO <rest>"      -> "<rest>"
//	"UPPER <rest>"     -> uppercased <rest>
//	anything else      -> "ERR unknown command"
func handleLine(line string) string {
	panic("TODO: implement handleLine")
}
