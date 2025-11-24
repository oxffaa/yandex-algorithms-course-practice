package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	in := readInput()

	result := sum(in)

	for _, it := range result {
		fmt.Printf("%v ", it)
	}
}

type Input struct {
	nx int
	x  []int

	nk int
	k  []int
}

func readInput() (res *Input) {

	res = &Input{}

	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	res.nx, _ = strconv.Atoi(scanner.Text())

	res.x = make([]int, res.nx)

	scanner.Scan()
	x := strings.Split(scanner.Text(), " ")
	for idx, it := range x {
		res.x[idx], _ = strconv.Atoi(it)
	}

	scanner.Scan()
	k := strings.Split(scanner.Text(), "")
	res.nk = len(k)
	res.k = make([]int, res.nk)
	for idx, it := range k {
		res.k[idx], _ = strconv.Atoi(it)
	}

	return
}

func sum(in *Input) []int {
	current := 0
	addition := 0

	maxLen := in.getMaxLen()

	result := make([]int, maxLen)

	for i := 1; i <= maxLen; i++ {
		current = addition + getDigit(in.x, in.nx, i) + getDigit(in.k, in.nk, i)
		if current >= 10 {
			current = current - 10
			addition = 1
		} else {
			addition = 0
		}

		result[maxLen-i] = current
	}

	if addition > 0 {
		result = append([]int{addition}, result...)
	}

	return result
}

func (i Input) getMaxLen() int {
	if i.nk > i.nx {
		return i.nk
	} else {
		return i.nx
	}
}

func getDigit(num []int, len int, shift int) int {
	if shift > len {
		return 0
	}

	return num[len-shift]
}
