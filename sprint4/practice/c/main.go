package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func main() {
	input := ReadInput()

	prefix := make([]int, len(input.s))

	current_hash := 0
	for idx, it := range input.s {
		current_hash *= input.a
		current_hash += int(it)
		current_hash %= input.m
		prefix[idx] = current_hash
	}

	qn := make([]int, len(input.s))
	q := 1
	qn[0] = q
	for i := 1; i < len(input.s); i++ {
		q *= input.a
		q %= input.m
		qn[i] = q
	}

	writer := bufio.NewWriter(os.Stdout)

	for _, it := range input.t {
		r := 0

		if it.l == 0 {
			r = prefix[it.r]
		} else {
			n := it.r - it.l + 1
			r = (prefix[it.r] + input.m) - (prefix[it.l-1]*qn[n])%input.m
			r %= input.m
		}

		writer.WriteString(strconv.Itoa(r))
		writer.WriteString("\n")
	}

	writer.Flush()
}

/*
	IO
*/

type substring struct {
	l, r int
}

type Input struct {
	a int
	m int
	s string
	t []substring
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

	scanner.Scan()
	n, _ := strconv.Atoi(scanner.Text())

	input.t = make([]substring, n)
	for idx := range input.t {
		scanner.Scan()
		nums := strings.Split(scanner.Text(), " ")
		input.t[idx].l, _ = strconv.Atoi(nums[0])
		input.t[idx].r, _ = strconv.Atoi(nums[1])

		input.t[idx].l--
		input.t[idx].r--
	}

	return
}
