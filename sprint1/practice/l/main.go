package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := readInput()

	result := find(in)

	fmt.Print(result)
}

type Input struct {
	a string
	b string
}

func readInput() (res *Input) {

	res = &Input{}

	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	res.a = scanner.Text()

	scanner.Scan()
	res.b = scanner.Text()

	return
}

func find(in *Input) string {
	var counter map[rune]int = make(map[rune]int)

	for _, it := range in.a {
		counter[it] += 1
	}

	for _, it := range in.b {
		val := counter[it]

		if val == 0 {
			return string(it)
		}

		counter[it] = val - 1
	}

	return ""
}
