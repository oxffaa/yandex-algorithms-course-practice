package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	input := ReadInput()

	res := Find(input)

	fmt.Printf("%v\n", res)
}

func Find(input []int) int {
	current := 0
	prefixes := make([]int, len(input))
	table := make(map[int]int)

	for idx, it := range input {
		if it == 0 {
			current--
		} else {
			current++
		}
		prefixes[idx] = current

		_, ok := table[current]
		if !ok {
			table[current] = idx
		}
	}

	max := 0
	for idx, it := range prefixes {
		if it == 0 && idx > max {
			max = idx + 1
		}

		start, ok := table[it]
		if ok {
			l := idx - start
			if l > max {
				max = l
			}
		}
	}

	return max
}

/*
	IO
*/

func ReadInput() (res []int) {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 200000), 200000)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	n, _ := strconv.Atoi(scanner.Text())

	if n == 0 {
		return make([]int, 0)
	}

	res = make([]int, n)

	scanner.Scan()
	nums := strings.Split(scanner.Text(), " ")
	for idx, it := range nums {
		res[idx], _ = strconv.Atoi(it)
	}

	return
}
