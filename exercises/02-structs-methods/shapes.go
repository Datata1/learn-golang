// Package shapes covers structs, methods, receivers, and embedding.
package shapes

// Rectangle is an axis-aligned rectangle with a width and height.
type Rectangle struct {
	Width  float64
	Height float64
}

// Area returns the area of the rectangle. Value receiver: it only reads.
func (r Rectangle) Area() float64 {
	panic("TODO: implement Rectangle.Area")
}

// Perimeter returns the perimeter of the rectangle.
func (r Rectangle) Perimeter() float64 {
	panic("TODO: implement Rectangle.Perimeter")
}

// Scale multiplies both dimensions by factor IN PLACE. Pointer receiver because
// it mutates the rectangle.
func (r *Rectangle) Scale(factor float64) {
	panic("TODO: implement Rectangle.Scale")
}

// Counter counts events. Its methods use pointer receivers so increments persist.
type Counter struct {
	count int
}

// Inc increases the counter by one.
func (c *Counter) Inc() {
	panic("TODO: implement Counter.Inc")
}

// Value returns the current count.
func (c *Counter) Value() int {
	panic("TODO: implement Counter.Value")
}

// Labeled embeds Counter, so Labeled values get Inc and Value for free
// (method promotion). This is composition, Go's substitute for inheritance.
type Labeled struct {
	Counter // embedded (no field name)
	Label   string
}

// Note: you do NOT implement Inc/Value on Labeled. They are promoted from the
// embedded Counter. The test verifies the promotion works.
