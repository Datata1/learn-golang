package safe

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestSafeCounterConcurrent(t *testing.T) {
	var c SafeCounter
	var wg sync.WaitGroup
	const goroutines, perG = 100, 1000

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < perG; j++ {
				c.Inc()
			}
		}()
	}
	wg.Wait()

	if got := c.Value(); got != goroutines*perG {
		t.Errorf("SafeCounter = %d; want %d (run with -race to catch the bug)", got, goroutines*perG)
	}
}

func TestSumConcurrent(t *testing.T) {
	nums := make([]int, 1000)
	want := 0
	for i := range nums {
		nums[i] = i
		want += i
	}
	for _, workers := range []int{1, 3, 8, 16} {
		if got := SumConcurrent(nums, workers); got != want {
			t.Errorf("SumConcurrent(workers=%d) = %d; want %d", workers, got, want)
		}
	}
}

func TestWaitOrCancel_Value(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 42
	got, err := WaitOrCancel(context.Background(), ch)
	if err != nil || got != 42 {
		t.Errorf("WaitOrCancel = (%d, %v); want (42, nil)", got, err)
	}
}

func TestWaitOrCancel_Cancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	ch := make(chan int) // nothing will ever be sent
	got, err := WaitOrCancel(ctx, ch)
	if err == nil {
		t.Fatalf("WaitOrCancel = (%d, nil); want a context error", got)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v; want context.DeadlineExceeded", err)
	}
}
