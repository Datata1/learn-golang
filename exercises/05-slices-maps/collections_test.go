package collections

import (
	"reflect"
	"testing"
)

func TestReverseInPlace(t *testing.T) {
	s := []int{1, 2, 3, 4, 5}
	got := Reverse(s)
	want := []int{5, 4, 3, 2, 1}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Reverse returned %v; want %v", got, want)
	}
	// It must mutate in place: the original backing array is now reversed.
	if !reflect.DeepEqual(s, want) {
		t.Errorf("Reverse should mutate in place; original is %v; want %v", s, want)
	}

	// Even length and empty.
	if got := Reverse([]int{1, 2}); !reflect.DeepEqual(got, []int{2, 1}) {
		t.Errorf("Reverse([1,2]) = %v; want [2 1]", got)
	}
	if got := Reverse([]int{}); len(got) != 0 {
		t.Errorf("Reverse([]) = %v; want empty", got)
	}
}

func TestFilter(t *testing.T) {
	even := func(n int) bool { return n%2 == 0 }
	got := Filter([]int{1, 2, 3, 4, 5, 6}, even)
	want := []int{2, 4, 6}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Filter(even) = %v; want %v", got, want)
	}
	if got := Filter([]int{1, 3, 5}, even); len(got) != 0 {
		t.Errorf("Filter with no matches = %v; want empty", got)
	}
}

func TestWordCount(t *testing.T) {
	got := WordCount("the cat sat on the mat the")
	want := map[string]int{"the": 3, "cat": 1, "sat": 1, "on": 1, "mat": 1}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("WordCount = %v; want %v", got, want)
	}
	if got := WordCount("   "); len(got) != 0 {
		t.Errorf("WordCount of blank = %v; want empty", got)
	}
}

func TestMergeCounts(t *testing.T) {
	a := map[string]int{"x": 1, "y": 2}
	b := map[string]int{"y": 3, "z": 4}
	got := MergeCounts(a, b)
	want := map[string]int{"x": 1, "y": 5, "z": 4}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("MergeCounts = %v; want %v", got, want)
	}
	// Inputs must be untouched.
	if a["y"] != 2 || b["y"] != 3 {
		t.Errorf("MergeCounts mutated an input map: a=%v b=%v", a, b)
	}
}
