// Package generics covers type parameters and constraints.
package generics

// Map applies f to every element of s and returns a new slice of the results.
func Map[T, U any](s []T, f func(T) U) []U {
	panic("TODO: implement generic Map")
}

// Filter returns a new slice with the elements of s for which keep returns true.
func Filter[T any](s []T, keep func(T) bool) []T {
	panic("TODO: implement generic Filter")
}

// Reduce folds s into a single value, starting from init and applying f to the
// running accumulator and each element in order.
func Reduce[T, U any](s []T, init U, f func(acc U, item T) U) U {
	panic("TODO: implement generic Reduce")
}

// Number is a constraint matching the common numeric types. The ~ means "any type
// whose underlying type is this", so named types like `type Celsius float64` match.
type Number interface {
	~int | ~int64 | ~float64
}

// Sum adds all elements of s. Works for any type satisfying Number.
func Sum[T Number](s []T) T {
	panic("TODO: implement generic Sum using the Number constraint")
}

// Keys returns the keys of m as a slice (in unspecified order).
func Keys[K comparable, V any](m map[K]V) []K {
	panic("TODO: implement generic Keys")
}
