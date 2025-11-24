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
	squares, k := ReadInput()

	median := Find(squares, k)

	fmt.Printf("%v\n", median)
}

func Find(squares []int, k int) int {
	sort.Ints(squares)

	start, end := 0, squares[len(squares)-1]-squares[0]
	for start < end {
		mid := (end + start) / 2

		if checkCount(squares, k, mid) {
			end = mid
		} else {
			start = mid + 1
		}
	}

	return start
}

func checkCount(squares []int, k, m int) bool {
	count := 0
	for lidx, ridx := 0, 1; ridx < len(squares); ridx++ {
		for squares[ridx]-squares[lidx] > m {
			lidx++
		}
		count += ridx - lidx
		if count >= k {
			return true
		}
	}
	return false
}

// read input

func ReadInput() (squares []int, k int) {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)
	scanner.Buffer(make([]byte, 1000000), 1000000)

	scanner.Scan()
	n, _ := strconv.Atoi(scanner.Text())

	squares = make([]int, n)

	scanner.Scan()
	arr := strings.Split(scanner.Text(), " ")
	for idx, it := range arr {
		squares[idx], _ = strconv.Atoi(it)
	}

	scanner.Scan()
	k, _ = strconv.Atoi(scanner.Text())

	return
}
