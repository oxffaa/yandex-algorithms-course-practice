package main

import "fmt"

func main() {
	var a, x, b, c int

	fmt.Scanf("%v", &a)
	fmt.Scanf("%v", &x)
	fmt.Scanf("%v", &b)
	fmt.Scanf("%v", &c)

	fmt.Println(a*x*x + b*x + c)
}
