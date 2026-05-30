package interfaces

import (
	"fmt"
	"io"
	"math"
	"testing"
)

func approx(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestCircleSatisfiesShape(t *testing.T) {
	// This line only compiles if *Circle's value type* satisfies Shape.
	var _ Shape = Circle{}
	c := Circle{Radius: 2}
	if got, want := c.Area(), math.Pi*4; !approx(got, want) {
		t.Errorf("Circle{2}.Area() = %v; want %v", got, want)
	}
}

func TestRectSatisfiesShape(t *testing.T) {
	var _ Shape = Rect{}
	r := Rect{W: 3, H: 4}
	if got := r.Area(); !approx(got, 12) {
		t.Errorf("Rect{3,4}.Area() = %v; want 12", got)
	}
}

func TestTotalArea(t *testing.T) {
	shapes := []Shape{
		Rect{W: 2, H: 3},  // 6
		Circle{Radius: 1}, // pi
		Rect{W: 5, H: 5},  // 25
	}
	want := 6 + math.Pi + 25
	if got := TotalArea(shapes); !approx(got, want) {
		t.Errorf("TotalArea = %v; want %v", got, want)
	}
	if got := TotalArea(nil); !approx(got, 0) {
		t.Errorf("TotalArea(nil) = %v; want 0", got)
	}
}

func TestCountingWriterIsAnIOWriter(t *testing.T) {
	// Must satisfy the standard io.Writer interface.
	var w io.Writer = &CountingWriter{}

	n, err := w.Write([]byte("hello")) // 5 bytes
	if err != nil || n != 5 {
		t.Fatalf("Write returned (%d, %v); want (5, nil)", n, err)
	}

	// The real payoff: it works with the standard library.
	fmt.Fprintf(w, " world!") // 7 more bytes

	cw := w.(*CountingWriter)
	if cw.Total() != 12 {
		t.Errorf("Total() = %d; want 12", cw.Total())
	}
}
