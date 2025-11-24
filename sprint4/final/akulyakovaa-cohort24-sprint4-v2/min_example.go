/*
	Example program demonstrating generic min function usage
	Akulyakov AA, cohort 24
	sprint 4, min function examples
*/

package main

import (
	"fmt"
)

func main() {
	fmt.Println("=== Generic Min Function Examples ===")

	// Integer examples
	fmt.Println("\n--- Integer Examples ---")
	fmt.Printf("Min(5, 3): %d\n", Min(5, 3))
	fmt.Printf("Min(10, 20, 5, 15): %d\n", Min(10, 20, 5, 15))
	fmt.Printf("Min(-5, -3, -10, -1): %d\n", Min(-5, -3, -10, -1))
	fmt.Printf("Min(100, 50, 75): %d\n", Min(100, 50, 75))

	// Float64 examples
	fmt.Println("\n--- Float64 Examples ---")
	fmt.Printf("Min(1.5, 2.7, 0.8): %.2f\n", Min(1.5, 2.7, 0.8))
	fmt.Printf("Min(3.14, 2.71): %.2f\n", Min(3.14, 2.71))
	fmt.Printf("Min(-1.5, -2.7, -0.8): %.2f\n", Min(-1.5, -2.7, -0.8))

	// Float32 examples
	fmt.Println("\n--- Float32 Examples ---")
	fmt.Printf("Min(1.5f, 2.7f, 0.8f): %.2f\n", Min(float32(1.5), float32(2.7), float32(0.8)))
	fmt.Printf("Min(10.5f, 5.2f): %.2f\n", Min(float32(10.5), float32(5.2)))

	// Different integer types
	fmt.Println("\n--- Different Integer Types ---")
	fmt.Printf("Min(int8): %d\n", Min(int8(127), int8(100), int8(50)))
	fmt.Printf("Min(int16): %d\n", Min(int16(32000), int16(1000), int16(500)))
	fmt.Printf("Min(int32): %d\n", Min(int32(1000000), int32(500000), int32(2000000)))
	fmt.Printf("Min(int64): %d\n", Min(int64(9223372036854775807), int64(1000000000000), int64(500000000000)))

	// Unsigned integer types
	fmt.Println("\n--- Unsigned Integer Types ---")
	fmt.Printf("Min(uint): %d\n", Min(uint(10), uint(5), uint(20)))
	fmt.Printf("Min(uint8): %d\n", Min(uint8(255), uint8(100), uint8(50)))
	fmt.Printf("Min(uint16): %d\n", Min(uint16(65535), uint16(1000), uint16(500)))
	fmt.Printf("Min(uint32): %d\n", Min(uint32(4294967295), uint32(1000000), uint32(500000)))
	fmt.Printf("Min(uint64): %d\n", Min(uint64(18446744073709551615), uint64(1000000000000), uint64(500000000000)))

	// Slice examples
	fmt.Println("\n--- Slice Examples ---")
	intSlice := []int{10, 5, 8, 3, 12, 1, 15}
	fmt.Printf("MinSlice(%v): %d\n", intSlice, MinSlice(intSlice))

	floatSlice := []float64{10.5, 5.2, 8.1, 3.9, 12.7, 1.1, 15.8}
	fmt.Printf("MinSlice(%v): %.2f\n", floatSlice, MinSlice(floatSlice))

	// Empty slice
	var emptySlice []int
	fmt.Printf("MinSlice(empty): %d\n", MinSlice(emptySlice))

	// Single element slice
	singleSlice := []int{42}
	fmt.Printf("MinSlice([42]): %d\n", MinSlice(singleSlice))

	// Min3 convenience function
	fmt.Println("\n--- Min3 Convenience Function ---")
	fmt.Printf("Min3(100, 50, 75): %d\n", Min3(100, 50, 75))
	fmt.Printf("Min3(1.1, 2.2, 0.5): %.2f\n", Min3(1.1, 2.2, 0.5))

	// Edge cases
	fmt.Println("\n--- Edge Cases ---")
	fmt.Printf("Min with identical values (5, 5, 5): %d\n", Min(5, 5, 5))
	fmt.Printf("Min with zero (0, 10, -5): %d\n", Min(0, 10, -5))
	fmt.Printf("Min with large numbers: %d\n", Min(999999999, 1000000000, 999999998))

	// Practical example: finding minimum in a series of measurements
	fmt.Println("\n--- Practical Example: Temperature Measurements ---")
	temperatures := []float64{23.5, 19.2, 25.8, 18.1, 22.3, 17.9, 24.6}
	minTemp := MinSlice(temperatures)
	fmt.Printf("Temperature readings: %v\n", temperatures)
	fmt.Printf("Minimum temperature: %.1f°C\n", minTemp)

	// Practical example: finding minimum processing time
	fmt.Println("\n--- Practical Example: Processing Times ---")
	processingTimes := []int{120, 95, 150, 88, 105, 92, 135} // in milliseconds
	minTime := MinSlice(processingTimes)
	fmt.Printf("Processing times (ms): %v\n", processingTimes)
	fmt.Printf("Fastest processing time: %d ms\n", minTime)

	fmt.Println("\n=== All examples completed successfully! ===")
}
