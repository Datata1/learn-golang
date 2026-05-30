package generics

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestMap(t *testing.T) {
	got := Map([]int{1, 2, 3}, func(n int) int { return n * n })
	if !reflect.DeepEqual(got, []int{1, 4, 9}) {
		t.Errorf("Map square = %v; want [1 4 9]", got)
	}
	// Type-changing map: int -> string.
	gotS := Map([]int{1, 2}, func(n int) string { return strings.Repeat("a", n) })
	if !reflect.DeepEqual(gotS, []string{"a", "aa"}) {
		t.Errorf("Map repeat = %v; want [a aa]", gotS)
	}
}

func TestFilter(t *testing.T) {
	got := Filter([]string{"a", "bb", "ccc", "d"}, func(s string) bool { return len(s) == 1 })
	if !reflect.DeepEqual(got, []string{"a", "d"}) {
		t.Errorf("Filter len==1 = %v; want [a d]", got)
	}
}

func TestReduce(t *testing.T) {
	sum := Reduce([]int{1, 2, 3, 4}, 0, func(acc, n int) int { return acc + n })
	if sum != 10 {
		t.Errorf("Reduce sum = %d; want 10", sum)
	}
	// Reduce can change type: []string -> int (total length).
	total := Reduce([]string{"ab", "cde"}, 0, func(acc int, s string) int { return acc + len(s) })
	if total != 5 {
		t.Errorf("Reduce total length = %d; want 5", total)
	}
}

func TestSum(t *testing.T) {
	if got := Sum([]int{1, 2, 3}); got != 6 {
		t.Errorf("Sum ints = %d; want 6", got)
	}
	if got := Sum([]float64{1.5, 2.5}); got != 4.0 {
		t.Errorf("Sum floats = %v; want 4", got)
	}
}

func TestKeys(t *testing.T) {
	got := Keys(map[string]int{"a": 1, "b": 2, "c": 3})
	sort.Strings(got)
	if !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Errorf("Keys = %v; want [a b c]", got)
	}
}
