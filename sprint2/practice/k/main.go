package main

import "fmt"

func main() {
	n := 0
	fmt.Scanf("%v", &n)
	res := fib(n)
	fmt.Printf("%v", res)
}

func fib(n int) int {
	if n == 0 || n == 1 {
		return 1
	} else {
		return fib(n-1) + fib(n-2)
	}
}
