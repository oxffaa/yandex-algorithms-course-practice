/*
	Tests for generic min function utilities
	Akulyakov AA, cohort 24
	sprint 4, utilities tests
*/

package main

import (
	"testing"
)

func TestMinInt(t *testing.T) {
	result := Min(5, 3)
	expected := 3
	if result != expected {
		t.Errorf("Min(5, 3) = %d, expected %d", result, expected)
	}

	result = Min(10, 20, 5, 15)
	expected = 5
	if result != expected {
		t.Errorf("Min(10, 20, 5, 15) = %d, expected %d", result, expected)
	}
}

func TestMinFloat64(t *testing.T) {
	result := Min(1.5, 2.7, 0.8)
	expected := 0.8
	if result != expected {
		t.Errorf("Min(1.5, 2.7, 0.8) = %f, expected %f", result, expected)
	}

	result = Min(3.14, 2.71)
	expected = 2.71
	if result != expected {
		t.Errorf("Min(3.14, 2.71) = %f, expected %f", result, expected)
	}
}

func TestMinFloat32(t *testing.T) {
	result := Min(float32(1.5), float32(2.7), float32(0.8))
	expected := float32(0.8)
	if result != expected {
		t.Errorf("Min(1.5f, 2.7f, 0.8f) = %f, expected %f", result, expected)
	}
}

func TestMinInt64(t *testing.T) {
	result := Min(int64(1000000000), int64(2000000000), int64(500000000))
	expected := int64(500000000)
	if result != expected {
		t.Errorf("Min with int64 failed: got %d, expected %d", result, expected)
	}
}

func TestMinUint(t *testing.T) {
	result := Min(uint(10), uint(5), uint(20))
	expected := uint(5)
	if result != expected {
		t.Errorf("Min with uint failed: got %d, expected %d", result, expected)
	}
}

func TestMinSliceInt(t *testing.T) {
	values := []int{10, 5, 8, 3, 12}
	result := MinSlice(values)
	expected := 3
	if result != expected {
		t.Errorf("MinSlice(%v) = %d, expected %d", values, result, expected)
	}
}

func TestMinSliceFloat(t *testing.T) {
	values := []float64{10.5, 5.2, 8.1, 3.9, 12.7}
	result := MinSlice(values)
	expected := 3.9
	if result != expected {
		t.Errorf("MinSlice(%v) = %f, expected %f", values, result, expected)
	}
}

func TestMinSliceEmpty(t *testing.T) {
	var values []int
	result := MinSlice(values)
	expected := 0 // zero value for int
	if result != expected {
		t.Errorf("MinSlice(empty) = %d, expected %d", result, expected)
	}
}

func TestMinSliceSingleElement(t *testing.T) {
	values := []int{42}
	result := MinSlice(values)
	expected := 42
	if result != expected {
		t.Errorf("MinSlice([42]) = %d, expected %d", result, expected)
	}
}

func TestMin3(t *testing.T) {
	result := Min3(100, 50, 75)
	expected := 50
	if result != expected {
		t.Errorf("Min3(100, 50, 75) = %d, expected %d", result, expected)
	}

	resultFloat := Min3(1.1, 2.2, 0.5)
	expectedFloat := 0.5
	if resultFloat != expectedFloat {
		t.Errorf("Min3(1.1, 2.2, 0.5) = %f, expected %f", resultFloat, expectedFloat)
	}
}

func TestMinNegativeNumbers(t *testing.T) {
	result := Min(-5, -3, -10, -1)
	expected := -10
	if result != expected {
		t.Errorf("Min(-5, -3, -10, -1) = %d, expected %d", result, expected)
	}

	resultFloat := Min(-1.5, -2.7, -0.8)
	expectedFloat := -2.7
	if resultFloat != expectedFloat {
		t.Errorf("Min(-1.5, -2.7, -0.8) = %f, expected %f", resultFloat, expectedFloat)
	}
}

func TestMinMixedPositiveNegative(t *testing.T) {
	result := Min(-5, 3, -10, 1)
	expected := -10
	if result != expected {
		t.Errorf("Min(-5, 3, -10, 1) = %d, expected %d", result, expected)
	}
}

func TestMinIdenticalValues(t *testing.T) {
	result := Min(5, 5, 5, 5)
	expected := 5
	if result != expected {
		t.Errorf("Min(5, 5, 5, 5) = %d, expected %d", result, expected)
	}
}

// Benchmark tests
func BenchmarkMinInt(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Min(10, 20, 5, 15, 8, 12, 3, 25)
	}
}

func BenchmarkMinSlice(b *testing.B) {
	values := []int{10, 20, 5, 15, 8, 12, 3, 25}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		MinSlice(values)
	}
}
