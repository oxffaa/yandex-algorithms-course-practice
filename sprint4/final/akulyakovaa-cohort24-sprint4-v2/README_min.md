# Generic Min Function for Go

A comprehensive, type-safe generic implementation of minimum value functions for all numeric types in Go.

## Features

- **Type Safety**: Leverages Go generics (1.18+) for compile-time type checking
- **Universal Numeric Support**: Works with all numeric types (`int`, `float64`, `uint`, etc.)
- **Multiple Interfaces**: Variable arguments, slice processing, and convenience functions
- **Zero Dependencies**: Pure Go standard library implementation
- **High Performance**: Optimized for speed with minimal overhead
- **Comprehensive Testing**: Full test coverage with benchmarks

## Supported Types

The `Numeric` interface constraint supports all Go numeric types:

### Signed Integers
- `int`, `int8`, `int16`, `int32`, `int64`

### Unsigned Integers  
- `uint`, `uint8`, `uint16`, `uint32`, `uint64`, `uintptr`

### Floating Point
- `float32`, `float64`

## API Reference

### Core Functions

#### `Min[T Numeric](first, second T, rest ...T) T`
Returns the minimum value among the provided arguments. Requires at least 2 arguments.

```go
Min(5, 3)           // returns 3
Min(1.5, 2.7, 0.8)  // returns 0.8
Min(10, 20, 5, 15)  // returns 5
```

#### `MinSlice[T Numeric](values []T) T`
Returns the minimum value in a slice. Returns zero value if slice is empty.

```go
MinSlice([]int{10, 5, 8, 3, 12})           // returns 3
MinSlice([]float64{1.5, 2.7, 0.8})         // returns 0.8
MinSlice([]int{})                          // returns 0 (zero value)
```

### Convenience Functions

#### `Min3[T Numeric](a, b, c T) T`
Optimized function for finding minimum of exactly 3 values.

```go
Min3(100, 50, 75)    // returns 50
Min3(1.1, 2.2, 0.5)  // returns 0.5
```

## Usage Examples

### Basic Usage

```go
package main

import (
    "fmt"
)

func main() {
    // Integer minimum
    result := Min(10, 5, 8, 3)
    fmt.Println(result) // Output: 3
    
    // Float minimum
    temp := Min(23.5, 19.2, 25.8, 18.1)
    fmt.Printf("Min temperature: %.1f°C\n", temp) // Output: Min temperature: 18.1°C
    
    // Slice processing
    scores := []int{85, 92, 78, 96, 88}
    lowest := MinSlice(scores)
    fmt.Printf("Lowest score: %d\n", lowest) // Output: Lowest score: 78
}
```

### Type-Specific Examples

```go
// Different integer types
minInt8 := Min(int8(127), int8(100), int8(50))           // 50
minUint := Min(uint(10), uint(5), uint(20))              // 5
minInt64 := Min(int64(1000000), int64(500000))           // 500000

// Different float types
minFloat32 := Min(float32(1.5), float32(2.7))           // 1.5
minFloat64 := Min(1.5, 2.7, 0.8)                        // 0.8
```

### Practical Applications

#### Temperature Monitoring
```go
temperatures := []float64{23.5, 19.2, 25.8, 18.1, 22.3, 17.9, 24.6}
minTemp := MinSlice(temperatures)
fmt.Printf("Coldest temperature: %.1f°C\n", minTemp)
```

#### Performance Metrics
```go
responseTimes := []int{120, 95, 150, 88, 105, 92, 135} // milliseconds
fastestResponse := MinSlice(responseTimes)
fmt.Printf("Best response time: %d ms\n", fastestResponse)
```

#### Financial Data
```go
stockPrices := []float64{125.50, 123.75, 127.25, 122.00, 126.80}
lowestPrice := MinSlice(stockPrices)
fmt.Printf("Minimum stock price: $%.2f\n", lowestPrice)
```

## Edge Cases

The implementation handles various edge cases gracefully:

```go
// Negative numbers
Min(-5, -3, -10, -1)        // returns -10

// Mixed positive/negative  
Min(-5, 3, -10, 1)          // returns -10

// Identical values
Min(5, 5, 5, 5)             // returns 5

// Empty slice
MinSlice([]int{})           // returns 0 (zero value)

// Single element
Min(42, 42)                 // returns 42
MinSlice([]int{42})         // returns 42
```

## Performance

The implementation is highly optimized for performance:

```
BenchmarkMinInt-8     	363347199	         3.182 ns/op
BenchmarkMinSlice-8   	342872816	         3.503 ns/op
```

- **Variable Arguments**: ~3.18 ns/op for 8 integers
- **Slice Processing**: ~3.50 ns/op for 8-element slice
- **Memory Efficient**: No additional allocations during computation
- **Cache Friendly**: Sequential memory access patterns

## Requirements

- Go 1.18 or later (for generics support)
- No external dependencies

## Testing

Run the comprehensive test suite:

```bash
# Run all tests
go test -v min_test.go utils.go

# Run benchmarks
go test -bench=. min_test.go utils.go

# Run example program
go run min_example.go utils.go
```

### Test Coverage

The implementation includes tests for:
- All numeric types (int, float, uint variants)
- Edge cases (empty slices, negative numbers, identical values)
- Performance benchmarks
- Practical usage scenarios

## Design Decisions

### Type Constraint
Uses Go's type constraints with `~` operator to support both built-in types and custom types based on numeric types:

```go
type Numeric interface {
    ~int | ~int8 | ~int16 | ~int32 | ~int64 |
    ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
    ~float32 | ~float64
}
```

### API Design
- **Required minimum arguments**: Prevents empty argument lists at compile time
- **Variadic support**: Allows flexible number of arguments
- **Slice variant**: Optimized for processing existing slices
- **Convenience functions**: Common use cases (Min3) with clear semantics

### Error Handling
- **Compile-time safety**: Type mismatches caught at compile time
- **Runtime safety**: Empty slices return zero value (documented behavior)
- **No panics**: Graceful handling of all edge cases

## License

This implementation is part of the Yandex Algorithms Sprint 4 coursework by Akulyakov AA, cohort 24.

## Contributing

This is an educational project. For production use, consider:
- Adding more sophisticated error handling
- Supporting complex numbers
- Adding statistical functions (max, average, median)
- Supporting custom comparison functions