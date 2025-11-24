package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	input := ReadInput()

	result := Hash(input)

	fmt.Printf("%v\n", result)
}

func Hash(input Input) int {

	res := 0

	for _, ch := range input.s {
		res *= input.a
		res += int(ch)
		res %= input.m
	}

	return res
}

/*
	IO
*/

type Input struct {
	a int
	m int
	s string
}

func ReadInput() (input Input) {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 10000000), 10000000)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	input.a, _ = strconv.Atoi(scanner.Text())

	scanner.Scan()
	input.m, _ = strconv.Atoi(scanner.Text())

	scanner.Scan()
	input.s = scanner.Text()

	return
}
