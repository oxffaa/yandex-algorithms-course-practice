/*
	Generic min function utilities for all numeric types
	Akulyakov AA, cohort 24
	sprint 4, utilities
*/

package main

// Numeric defines a constraint for all numeric types
type Numeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// Min returns the minimum value among the provided arguments
// Requires at least 2 arguments
func Min[T Numeric](first, second T, rest ...T) T {
	min := first
	if second < min {
		min = second
	}

	for _, value := range rest {
		if value < min {
			min = value
		}
	}

	return min
}

// MinSlice returns the minimum value in a slice
// Returns zero value if slice is empty
func MinSlice[T Numeric](values []T) T {
	var min T
	if len(values) == 0 {
		return min
	}

	min = values[0]
	for _, value := range values[1:] {
		if value < min {
			min = value
		}
	}

	return min
}

// Min3 is a convenience function for finding minimum of exactly 3 values
func Min3[T Numeric](a, b, c T) T {
	return Min(a, b, c)
}

// Examples:
// Min(5, 3) -> 3
// Min(1.5, 2.7, 0.8) -> 0.8
// Min(10, 20, 5, 15) -> 5
// MinSlice([]int{10, 5, 8, 3, 12}) -> 3
// Min3(100, 50, 75) -> 50
