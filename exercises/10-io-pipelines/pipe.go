// Package pipe covers io.Reader/io.Writer composition.
package pipe

import "io"

// CountBytes reads r to EOF and returns the total number of bytes, without
// loading the whole stream into memory at once.
func CountBytes(r io.Reader) (int64, error) {
	panic("TODO: implement CountBytes (stream it; io.Copy to io.Discard works)")
}

// UpperReader wraps another io.Reader and upper-cases ASCII letters as bytes
// stream through it. It is itself an io.Reader (decorator pattern).
type UpperReader struct {
	R io.Reader
}

// Read reads from the underlying reader, upper-cases the bytes just read, and
// returns the same count/error the underlying Read produced.
func (u *UpperReader) Read(p []byte) (int, error) {
	panic("TODO: implement UpperReader.Read")
}

// Tee copies everything from src into BOTH w1 and w2, returning the number of
// bytes copied.
func Tee(src io.Reader, w1, w2 io.Writer) (int64, error) {
	panic("TODO: implement Tee using io.MultiWriter + io.Copy")
}
