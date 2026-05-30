package concurrency

import (
	"sort"
	"testing"
	"time"
)

func TestGenerator(t *testing.T) {
	var got []int
	for v := range Generator(5) {
		got = append(got, v)
	}
	want := []int{1, 2, 3, 4, 5}
	if len(got) != 5 {
		t.Fatalf("Generator(5) yielded %v; want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Generator(5) = %v; want %v", got, want)
		}
	}
}

func TestSquareWorkers(t *testing.T) {
	jobs := make(chan int)
	go func() {
		for i := 1; i <= 6; i++ {
			jobs <- i
		}
		close(jobs)
	}()

	got := SquareWorkers(jobs, 3)
	sort.Ints(got)
	want := []int{1, 4, 9, 16, 25, 36}
	if len(got) != len(want) {
		t.Fatalf("SquareWorkers returned %v; want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("SquareWorkers = %v; want %v", got, want)
		}
	}
}

func TestFirstResponse(t *testing.T) {
	fast := make(chan string, 1)
	slow := make(chan string, 1)

	go func() {
		fast <- "fast"
	}()
	go func() {
		time.Sleep(50 * time.Millisecond)
		slow <- "slow"
	}()

	if got := FirstResponse(fast, slow); got != "fast" {
		t.Errorf("FirstResponse = %q; want \"fast\"", got)
	}
}
