package tcpserver

import (
	"bufio"
	"fmt"
	"net"
	"testing"
	"time"
)

func TestHandleLine(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"PING", "PONG"},
		{"ECHO hello world", "hello world"},
		{"UPPER hello", "HELLO"},
		{"UPPER abc def", "ABC DEF"},
		{"FROB x", "ERR unknown command"},
		{"", "ERR unknown command"},
	}
	for _, tc := range tests {
		if got := handleLine(tc.in); got != tc.want {
			t.Errorf("handleLine(%q) = %q; want %q", tc.in, got, tc.want)
		}
	}
}

func TestServerIntegration(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	go Serve(ln) // returns when ln is closed at end of test

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(2 * time.Second))

	r := bufio.NewReader(conn)
	exchange := func(req, want string) {
		t.Helper()
		fmt.Fprintln(conn, req)
		got, err := r.ReadString('\n')
		if err != nil {
			t.Fatalf("read reply to %q: %v", req, err)
		}
		if got != want+"\n" {
			t.Errorf("%q -> %q; want %q", req, got, want+"\n")
		}
	}

	exchange("PING", "PONG")
	exchange("ECHO hi there", "hi there")
	exchange("UPPER go", "GO")
	exchange("BOGUS", "ERR unknown command")
}
