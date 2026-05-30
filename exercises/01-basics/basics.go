// Package basics covers Go fundamentals: functions, control flow, and loops.
package basics

// Sum returns the sum of a and b.
func Sum(a, b int) int {
	panic("TODO: implement Sum")
}

// Max returns the largest value in nums and true. If nums is empty it returns
// 0 and false. This "comma ok" pattern (value, found) is idiomatic Go.
func Max(nums []int) (int, bool) {
	panic("TODO: implement Max")
}

// FizzBuzz returns a slice of length n where index i (1-based: position i+1)
// holds:
//   - "FizzBuzz" if the number is divisible by both 3 and 5
//   - "Fizz" if divisible by 3
//   - "Buzz" if divisible by 5
//   - the number as a decimal string otherwise (use strconv.Itoa)
func FizzBuzz(n int) []string {
	panic("TODO: implement FizzBuzz")
}

// Fib returns the nth Fibonacci number (Fib(0)==0, Fib(1)==1, Fib(2)==1, ...).
// Implement it iteratively with a for loop, not with recursion.
func Fib(n int) int {
	panic("TODO: implement Fib")
}

// IsPrime reports whether n is a prime number. n < 2 is not prime.
func IsPrime(n int) bool {
	panic("TODO: implement IsPrime")
}
