package main

import (
	"fmt"
)

func main() {
	input := readInput()

	i, j := 0, input.n-1
	for i != j {
		sum := input.cheaps[i] + input.cheaps[j]

		if sum == input.sum {
			fmt.Printf("%v %v", input.cheaps[i], input.cheaps[j])
			return
		} else if sum > input.sum {
			j -= 1
		} else { // sum < input.sum
			i += 1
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
