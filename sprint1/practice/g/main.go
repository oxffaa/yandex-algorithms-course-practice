package main

import (
	"fmt"
	"strconv"
)

func main() {
	var number int
	fmt.Scanf("%v", &number)

	result := toBinary(number)

	fmt.Print(result)
}

func toBinary(number int) (result string) {
	current := number

	for current >= 2 {
		q, r := divmod(current, 2)
		current = q
		result = strconv.Itoa(r) + result
	}

	result = strconv.Itoa(current) + result
	return
}

func divmod(num, base int) (q, r int) {
	q = num / base
	r = num % base
	return
}
