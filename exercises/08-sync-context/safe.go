// Package safe covers sync primitives and context-based cancellation.
package safe

import "context"

// SafeCounter is a counter safe for concurrent use by multiple goroutines.
// Embed a sync.Mutex (or hold one as a field) and guard the count with it.
type SafeCounter struct {
	// TODO: add a sync.Mutex and an int count field.
}

// Inc increments the counter. Must be safe to call concurrently.
func (c *SafeCounter) Inc() {
	panic("TODO: implement SafeCounter.Inc with a mutex")
}

// Value returns the current count. Must be safe to call concurrently.
func (c *SafeCounter) Value() int {
	panic("TODO: implement SafeCounter.Value with a mutex")
}

// SumConcurrent sums nums using `workers` goroutines and returns the total.
// Split the work, combine partial results without data races (a mutex or a
// channel of partial sums both work). Use a sync.WaitGroup to wait for completion.
func SumConcurrent(nums []int, workers int) int {
	panic("TODO: implement SumConcurrent (race-free)")
}

// WaitOrCancel blocks until either a value arrives on ch (return it and nil) or
// ctx is cancelled/times out (return 0 and ctx.Err()). Use select.
func WaitOrCancel(ctx context.Context, ch <-chan int) (int, error) {
	panic("TODO: implement WaitOrCancel using select on ch and ctx.Done()")
}
