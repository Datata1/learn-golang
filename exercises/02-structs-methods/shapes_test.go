package shapes

import (
	"math"
	"testing"
)

func almostEqual(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestRectangleArea(t *testing.T) {
	r := Rectangle{Width: 3, Height: 4}
	if got := r.Area(); !almostEqual(got, 12) {
		t.Errorf("Area() = %v; want 12", got)
	}
	if got := r.Perimeter(); !almostEqual(got, 14) {
		t.Errorf("Perimeter() = %v; want 14", got)
	}
}

func TestRectangleScale(t *testing.T) {
	r := Rectangle{Width: 3, Height: 4}
	r.Scale(2)
	if !almostEqual(r.Width, 6) || !almostEqual(r.Height, 8) {
		t.Errorf("after Scale(2): got %+v; want {Width:6 Height:8}", r)
	}
	if got := r.Area(); !almostEqual(got, 48) {
		t.Errorf("Area() after scale = %v; want 48", got)
	}
}

func TestCounter(t *testing.T) {
	var c Counter
	if c.Value() != 0 {
		t.Fatalf("new Counter Value() = %d; want 0", c.Value())
	}
	c.Inc()
	c.Inc()
	c.Inc()
	if c.Value() != 3 {
		t.Errorf("after 3 Inc(): Value() = %d; want 3", c.Value())
	}
}

func TestEmbeddingPromotion(t *testing.T) {
	l := Labeled{Label: "hits"}
	l.Inc() // promoted from embedded Counter
	l.Inc()
	if l.Value() != 2 {
		t.Errorf("Labeled.Value() = %d; want 2 (method promotion failed?)", l.Value())
	}
	if l.Label != "hits" {
		t.Errorf("Label = %q; want \"hits\"", l.Label)
	}
}
