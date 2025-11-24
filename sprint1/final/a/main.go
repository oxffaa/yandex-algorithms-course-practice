/*
	https://contest.yandex.ru/contest/22450/run-report/66548432/
	Akulyakov AA, cohort 24
	sprint 1, task a
*/

package main

import (
	"bufio"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {

	in := readInput()

	result := buildDistanceMap(in)

	printResult(result)
}

type Input struct {
	n      int
	street []int
}

func readInput() (res *Input) {
	res = &Input{}

	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)

	/*
		n (1 ≤ n ≤ 10^6)
		so try n * 2
	*/
	const BufferSize = 20000000
	scanner.Buffer(make([]byte, BufferSize), BufferSize)

	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	res.n, _ = strconv.Atoi(scanner.Text())

	res.street = make([]int, res.n)

	scanner.Scan()
	street := strings.Split(scanner.Text(), " ")
	for idx, it := range street {
		res.street[idx], _ = strconv.Atoi(it)
	}

	return
}

func buildDistanceMap(in *Input) (res []int) {
	/*
		initialize result array
	*/
	res = make([]int, in.n)
	for i := 0; i < in.n; i++ {
		res[i] = math.MaxInt32
	}

	/*
		use 2 pointers
		first iterates from begin to end
		second iterates from end to begin
	*/
	distance_from_end, distance_from_begin := math.MaxInt32, math.MaxInt32
	for i := 0; i < in.n; i++ {
		// handle first pointer
		if in.street[i] == 0 {
			distance_from_begin = 0
		}
		if res[i] > distance_from_begin {
			res[i] = distance_from_begin
		}

		// handle second pointer
		j := in.n - 1 - i
		if in.street[j] == 0 {
			distance_from_end = 0
		}
		if res[j] > distance_from_end {
			res[j] = distance_from_end
		}

		distance_from_begin += 1
		distance_from_end += 1
	}

	return
}

func printResult(res []int) {
	writer := bufio.NewWriter(os.Stdout)
	for _, it := range res {
		writer.WriteString(strconv.Itoa(it) + " ")
	}
	writer.Flush()
}
