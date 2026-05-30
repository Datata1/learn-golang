// Package interfaces covers implicit interface satisfaction and small interfaces.
package interfaces

import "math"

// Shape is anything with an area. Note how small this interface is.
type Shape interface {
	Area() float64
}

// Circle has a radius.
type Circle struct {
	Radius float64
}

// Area must make Circle satisfy Shape. Area of a circle is pi * r^2
// (use math.Pi).
func (c Circle) Area() float64 {
	panic("TODO: implement Circle.Area so Circle satisfies Shape")
}

// Rect has width and height.
type Rect struct {
	W, H float64
}

// Area must make Rect satisfy Shape.
func (r Rect) Area() float64 {
	panic("TODO: implement Rect.Area so Rect satisfies Shape")
}

// TotalArea sums the areas of all shapes. This works for any mix of concrete
// types because they all satisfy Shape — that's polymorphism via interfaces.
func TotalArea(shapes []Shape) float64 {
	panic("TODO: implement TotalArea")
}

// CountingWriter satisfies io.Writer (Write([]byte) (int, error)) and tracks the
// total number of bytes written through it. Because it's an io.Writer, it can be
// passed to fmt.Fprintf, io.Copy, etc.
type CountingWriter struct {
	total int
}

// Write records len(p) bytes and reports them as written with no error.
func (cw *CountingWriter) Write(p []byte) (int, error) {
	panic("TODO: implement CountingWriter.Write")
}

// Total returns the number of bytes written so far.
func (cw *CountingWriter) Total() int {
	panic("TODO: implement CountingWriter.Total")
}

// ensure math is used even before you implement (remove if you like once done).
var _ = math.Pi
