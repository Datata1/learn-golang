package bench

import (
	"fmt"
	"strings"
	"testing"
)

func sampleParts(n int) []string {
	parts := make([]string, n)
	for i := range parts {
		parts[i] = fmt.Sprintf("part-%d/", i)
	}
	return parts
}

// Correctness: both implementations must agree, and match a known-good join.
func TestConcatEquivalent(t *testing.T) {
	for _, n := range []int{0, 1, 5, 100} {
		parts := sampleParts(n)
		want := strings.Join(parts, "")
		if got := ConcatNaive(parts); got != want {
			t.Errorf("ConcatNaive(n=%d) = %q; want %q", n, got, want)
		}
		if got := ConcatBuilder(parts); got != want {
			t.Errorf("ConcatBuilder(n=%d) = %q; want %q", n, got, want)
		}
	}
}

var benchParts = sampleParts(1000)

func BenchmarkConcatNaive(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = ConcatNaive(benchParts)
	}
}

func BenchmarkConcatBuilder(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = ConcatBuilder(benchParts)
	}
}
