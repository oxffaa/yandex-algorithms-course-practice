package main

import (
	"fmt"
)

func main() {
	input := readInput()

	for i := 0; i < input.n; i++ {
		for j := i + 1; j < input.n; j++ {
			if (input.cheaps[i] + input.cheaps[j]) == input.sum {
				fmt.Printf("%v %v", input.cheaps[i], input.cheaps[j])
				return
			}
		}
	}

	fmt.Println("None")
}

type Input struct {
	n      int
	cheaps []int
	sum    int
}

func readInput() (res *Input) {
	res = &Input{}

	fmt.Scanf("%v", &res.n)

	res.cheaps = make([]int, res.n)

	for i := 0; i < res.n; i++ {
		fmt.Scanf("%v", &res.cheaps[i])
	}

	fmt.Scanf("%v", &res.sum)

	return
}
