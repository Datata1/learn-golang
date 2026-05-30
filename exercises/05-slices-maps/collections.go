// Package collections covers slice mechanics and maps.
package collections

// Reverse reverses s IN PLACE (mutating the caller's slice) and returns it for
// convenience. Do not allocate a new slice.
func Reverse(s []int) []int {
	panic("TODO: implement in-place Reverse")
}

// Filter returns a NEW slice containing the elements of s for which keep returns
// true, preserving order. If nothing passes, return an empty (non-nil is fine)
// slice.
func Filter(s []int, keep func(int) bool) []int {
	panic("TODO: implement Filter")
}

// WordCount returns a map from each whitespace-separated word in text to the
// number of times it appears. Use strings.Fields to split.
func WordCount(text string) map[string]int {
	panic("TODO: implement WordCount")
}

// MergeCounts returns a NEW map with the summed counts of a and b. Neither input
// is modified.
func MergeCounts(a, b map[string]int) map[string]int {
	panic("TODO: implement MergeCounts")
}
