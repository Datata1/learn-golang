// Package bench covers benchmarking and allocation reduction.
package bench

// ConcatNaive joins parts into one string by repeated += concatenation.
// This is intentionally the SLOW version: each += allocates a new string and
// copies. Implement it the naive way so the benchmark can contrast it.
func ConcatNaive(parts []string) string {
	panic("TODO: implement ConcatNaive with a += loop")
}

// ConcatBuilder produces the identical result as ConcatNaive but using
// strings.Builder with Grow to preallocate, targeting few allocations.
func ConcatBuilder(parts []string) string {
	panic("TODO: implement ConcatBuilder with strings.Builder + Grow")
}
