package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	input := readInput()

	if input.n == 1 {
		fmt.Print("1")
		return
	}

	result := calculateChaotics(input)

	fmt.Printf("%v", result)
}

type Input struct {
	n    int
	data []int
}

func readInput() (res *Input) {
	res = &Input{}

	fmt.Scanf("%v", &res.n)

	if res.n == 1 {
		return
	}

	res.data = make([]int, res.n)

	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 500000), 500000)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	line := scanner.Text()
	values := strings.Split(line, " ")

	for i, v := range values {
		res.data[i], _ = strconv.Atoi(v)
	}

	return
}

func calculateChaotics(in *Input) int {
	res := 0

	for i := 0; i < in.n; i++ {
		if (i-1 < 0 || in.data[i-1] < in.data[i]) &&
			(i+1 >= in.n || in.data[i] > in.data[i+1]) {
			res++
		}
	}

	return res
}
