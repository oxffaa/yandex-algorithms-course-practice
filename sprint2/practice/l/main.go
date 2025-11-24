package main

import (
	"fmt"
	"math"
)

func main() {
	n := 0
	k := 0

	fmt.Scanf("%v", &n)
	fmt.Scanf("%v", &k)

	res := fib(n, int(math.Pow10(k)))

	fmt.Printf("%v", res)
}

func fib(n, m int) int {
	current := 0
	prev := 0

	for i := 0; i <= n; i++ {
		if i == 0 {
			current = 1
		} else {
			current, prev = (current%m+prev%m)%m, current
		}
	}

	return current
}
