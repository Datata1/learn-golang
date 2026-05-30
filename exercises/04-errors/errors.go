// Package errs covers errors-as-values: sentinels, wrapping, Is/As, custom types.
package errs

import "errors"

// ErrDivByZero is a sentinel error returned when dividing by zero.
var ErrDivByZero = errors.New("division by zero")

// Div returns a/b, or ErrDivByZero if b == 0.
func Div(a, b int) (int, error) {
	panic("TODO: implement Div; return ErrDivByZero when b == 0")
}

// ErrUserNotFound is a sentinel for a missing user.
var ErrUserNotFound = errors.New("user not found")

// users is our fake database.
var users = map[string]string{
	"u1": "Ada",
	"u2": "Alan",
}

// LookupUser returns the name for id. If id is unknown it returns an error that
// WRAPS ErrUserNotFound (use fmt.Errorf with %w) and includes the id for context.
// errors.Is(err, ErrUserNotFound) must report true on the result.
func LookupUser(id string) (string, error) {
	panic("TODO: implement LookupUser with a wrapped ErrUserNotFound")
}

// ValidationError is a custom error type carrying which field failed and why.
// It must satisfy the error interface by implementing Error() string.
type ValidationError struct {
	Field string
	Msg   string
}

// Error makes ValidationError satisfy the error interface.
func (e *ValidationError) Error() string {
	panic("TODO: implement ValidationError.Error, e.g. \"field X: msg\"")
}

// Validate checks that name is non-empty and age is >= 0. On failure it returns a
// *ValidationError naming the offending field ("name" or "age"). Check name first.
func Validate(name string, age int) error {
	panic("TODO: implement Validate returning *ValidationError on bad input")
}
