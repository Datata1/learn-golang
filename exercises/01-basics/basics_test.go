package basics

import (
	"reflect"
	"testing"
)

func TestSum(t *testing.T) {
	tests := []struct {
		a, b, want int
	}{
		{2, 3, 5},
		{0, 0, 0},
		{-4, 1, -3},
		{100, 200, 300},
	}
	for _, tc := range tests {
		if got := Sum(tc.a, tc.b); got != tc.want {
			t.Errorf("Sum(%d, %d) = %d; want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestMax(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		want   int
		wantOK bool
	}{
		{"normal", []int{3, 7, 2, 9, 4}, 9, true},
		{"single", []int{42}, 42, true},
		{"negatives", []int{-5, -2, -9}, -2, true},
		{"empty", []int{}, 0, false},
		{"nil", nil, 0, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := Max(tc.nums)
			if got != tc.want || ok != tc.wantOK {
				t.Errorf("Max(%v) = (%d, %t); want (%d, %t)", tc.nums, got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

func TestFizzBuzz(t *testing.T) {
	got := FizzBuzz(15)
	want := []string{"1", "2", "Fizz", "4", "Buzz", "Fizz", "7", "8", "Fizz", "Buzz", "11", "Fizz", "13", "14", "FizzBuzz"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FizzBuzz(15) =\n  %v\nwant\n  %v", got, want)
	}
}

func TestFib(t *testing.T) {
	tests := []struct {
		n, want int
	}{
		{0, 0}, {1, 1}, {2, 1}, {3, 2}, {4, 3}, {5, 5}, {10, 55}, {20, 6765},
	}
	for _, tc := range tests {
		if got := Fib(tc.n); got != tc.want {
			t.Errorf("Fib(%d) = %d; want %d", tc.n, got, tc.want)
		}
	}
}

func TestIsPrime(t *testing.T) {
	primes := map[int]bool{
		-1: false, 0: false, 1: false, 2: true, 3: true, 4: false,
		5: true, 9: false, 17: true, 25: false, 29: true, 97: true, 100: false,
	}
	for n, want := range primes {
		if got := IsPrime(n); got != want {
			t.Errorf("IsPrime(%d) = %t; want %t", n, got, want)
		}
	}
}
