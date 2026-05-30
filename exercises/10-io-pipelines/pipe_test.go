package pipe

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestCountBytes(t *testing.T) {
	n, err := CountBytes(strings.NewReader("hello world"))
	if err != nil {
		t.Fatalf("CountBytes error: %v", err)
	}
	if n != 11 {
		t.Errorf("CountBytes = %d; want 11", n)
	}
	if n, _ := CountBytes(strings.NewReader("")); n != 0 {
		t.Errorf("CountBytes(empty) = %d; want 0", n)
	}
}

func TestUpperReader(t *testing.T) {
	ur := &UpperReader{R: strings.NewReader("Hello, Gophers 123!")}
	got, err := io.ReadAll(ur)
	if err != nil {
		t.Fatalf("ReadAll error: %v", err)
	}
	if string(got) != "HELLO, GOPHERS 123!" {
		t.Errorf("UpperReader = %q; want %q", got, "HELLO, GOPHERS 123!")
	}
}

func TestUpperReader_SmallBuffer(t *testing.T) {
	// Read with a tiny buffer to ensure it works across multiple Read calls.
	ur := &UpperReader{R: strings.NewReader("abcdef")}
	buf := make([]byte, 2)
	var out []byte
	for {
		n, err := ur.Read(buf)
		out = append(out, buf[:n]...)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("Read error: %v", err)
		}
	}
	if string(out) != "ABCDEF" {
		t.Errorf("chunked UpperReader = %q; want ABCDEF", out)
	}
}

func TestTee(t *testing.T) {
	var a, b bytes.Buffer
	n, err := Tee(strings.NewReader("stream"), &a, &b)
	if err != nil {
		t.Fatalf("Tee error: %v", err)
	}
	if n != 6 || a.String() != "stream" || b.String() != "stream" {
		t.Errorf("Tee n=%d a=%q b=%q; want 6/stream/stream", n, a.String(), b.String())
	}
}
