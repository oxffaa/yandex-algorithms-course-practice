package main

import (
	"fmt"
)

func main() {
	var (
		n int

		first  []int
		second []int
	)

	fmt.Scanln(&n)

	first = read_array(n)
	second = read_array(n)

	for i := 0; i < n; i++ {
		fmt.Printf("%v ", first[i])
		fmt.Printf("%v ", second[i])
	}

	fmt.Println()
}

func read_array(n int) (result []int) {
	result = make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scanf("%v", &result[i])
	}
	return
}
