// Package concurrency covers goroutines, channels, and select.
package concurrency

// Generator returns a channel that yields the integers 1..n in order and is then
// closed. Do the sending in a goroutine so this returns immediately and the caller
// can range over the result.
func Generator(n int) <-chan int {
	panic("TODO: implement Generator (send in a goroutine, close when done)")
}

// SquareWorkers reads every value from jobs, squares it using `workers` concurrent
// goroutines (fan-out), and returns a slice of all results. Order does not matter.
//
// Suggested shape:
//   - make a results channel
//   - start `workers` goroutines, each ranging over jobs and sending n*n to results
//   - a sync.WaitGroup tracks the workers; one goroutine does wg.Wait() then
//     close(results)
//   - the main body ranges over results, appending to a slice, and returns it
func SquareWorkers(jobs <-chan int, workers int) []int {
	panic("TODO: implement SquareWorkers (fan-out/fan-in)")
}

// FirstResponse returns the value from whichever of a or b sends first, using a
// select statement.
func FirstResponse(a, b <-chan string) string {
	panic("TODO: implement FirstResponse using select")
}
