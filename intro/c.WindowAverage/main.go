package main

import "fmt"

func main() {
	input := read_input()

	var current_window float64 = 0

	for i := 0; i < input.k; i++ {
		current_window = current_window + float64(input.measures[i])
	}
	current_window = current_window / float64(input.k)

	fmt.Printf("%v ", current_window)

	iterations := input.n - input.k
	for i := 0; i < iterations; i++ {
		current_window =
			current_window -
				float64(input.measures[i])/float64(input.k) +
				float64(input.measures[i+input.k])/float64(input.k)

		fmt.Printf("%v ", current_window)
	}
}

type Input struct {
	n        int
	measures []int
	k        int
}

func read_input() (res *Input) {
	res = &Input{}

	fmt.Scanf("%v", &res.n)

	res.measures = make([]int, res.n)

	for i := 0; i < res.n; i++ {
		fmt.Scanf("%v", &res.measures[i])
	}

	fmt.Scanf("%v", &res.k)

	return
}
