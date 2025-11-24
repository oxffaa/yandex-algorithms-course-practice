package main

import "testing"

func TestSingleT(t *testing.T) {
	input := &Input{
		n:    1,
		data: []int{0},
	}
	result := calculateChaotics(input)

	if result != 1 {
		t.Error("Expected 1, got ", result)
	}
}

func TestNegativeT(t *testing.T) {
	input := &Input{
		n:    8,
		data: []int{-10, -5, -10, -1, -2, -3, -2, -4},
	}
	result := calculateChaotics(input)

	if result != 3 {
		t.Error("Expected 3, got ", result)
	}
}

func TestExample1(t *testing.T) {
	input := &Input{
		n:    7,
		data: []int{-1, -10, -8, 0, 2, 0, 5},
	}
	result := calculateChaotics(input)

	if result != 3 {
		t.Error("Expected 3, got ", result)
	}
}

func TestExample2(t *testing.T) {
	input := &Input{
		n:    5,
		data: []int{1, 2, 5, 4, 8},
	}
	result := calculateChaotics(input)

	if result != 2 {
		t.Error("Expected 2, got ", result)
	}
}
