package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	input := readInput()

	// fmt.Printf("n,m: %v,%v\n", input.n, input.m)
	// fmt.Printf("data: %v\n", input.data)
	// fmt.Printf("i,j: %v,%v\n", input.i, input.j)

	result := getNeighbors(input)

	for _, it := range result {
		fmt.Printf("%v ", it)
	}

}

type Input struct {
	n    int
	m    int
	data []int
	i    int
	j    int
}

func readInput() (res *Input) {
	res = &Input{}

	fmt.Scanf("%v", &res.n)
	fmt.Scanf("%v", &res.m)

	res.data = make([]int, res.n*res.m)

	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	for i := 0; i < res.n; i++ {
		scanner.Scan()

		line := scanner.Text()
		values := strings.Split(line, " ")

		for j, v := range values {
			res.data[i*res.m+j], _ = strconv.Atoi(v)
		}
	}

	scanner.Scan()
	line := scanner.Text()
	res.i, _ = strconv.Atoi(line)

	scanner.Scan()
	line = scanner.Text()
	res.j, _ = strconv.Atoi(line)

	return
}

func getNeighbors(in *Input) []int {
	res := []int{}

	res = addNeighbor(in, res, in.i, in.j-1)
	res = addNeighbor(in, res, in.i, in.j+1)
	res = addNeighbor(in, res, in.i-1, in.j)
	res = addNeighbor(in, res, in.i+1, in.j)

	sort.Ints(res)

	return res
}

func addNeighbor(in *Input, n []int, i int, j int) []int {

	if i < 0 || j < 0 || i >= in.n || j >= in.m {
		return n
	}

	return append(n, in.data[i*in.m+j])
}
