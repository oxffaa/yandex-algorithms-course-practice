package main

import "fmt"

func main() {
	var a, b, c int

	fmt.Scanf("%v", &a)
	fmt.Scanf("%v", &b)
	fmt.Scanf("%v", &c)

	var ae = isEven(a)
	var be = isEven(b)
	var ce = isEven(c)

	if (ae == be) && (ae == ce) {
		fmt.Print("WIN")
	} else {
		fmt.Print("FAIL")
	}
}

func isEven(x int) bool {
	return x%2 == 0
}
