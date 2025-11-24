package main

import (
	"bufio"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	input := ReadInput()

	result := Find(input)

	WriteResult(result)
}

type pair struct {
	v1, v2 int
}

func Find(input *Input) (res [][4]int) {
	n := len(input.arr)
	sumsCache := make(map[int][]pair, n)
	for i := 0; i < n-1; i++ {
		for j := i + 1; j < n; j++ {
			sum := input.arr[i] + input.arr[j]
			lst, ok := sumsCache[sum]
			if ok {
				sumsCache[sum] = append(lst, pair{i, j})
			} else {
				sumsCache[sum] = []pair{{i, j}}
			}
		}
	}

	resultHash := make(map[[4]int]bool)
	for i := 0; i < n-1; i++ {
		for j := i + 1; j < n; j++ {
			sum := input.arr[i] + input.arr[j]
			need := input.target - sum

			pairs, ok := sumsCache[need]
			if ok {
				for _, pair := range pairs {
					if pair.v1 != i && pair.v2 != j && pair.v1 != j && pair.v2 != i {
						fourSum := [4]int{
							input.arr[i],
							input.arr[j],
							input.arr[pair.v1],
							input.arr[pair.v2],
						}
						sort.Ints(fourSum[:])
						resultHash[fourSum] = true
					}
				}
			}
		}
	}

	res = make([][4]int, 0, len(resultHash))
	for arr := range resultHash {
		res = append(res, arr)
	}

	sortWrapper := sortImpl{res}
	sort.Sort(&sortWrapper)

	return
}

/*
	Result sorting
*/

type sortImpl struct {
	r [][4]int
}

func (s *sortImpl) Less(i, j int) bool {
	for idx := 0; idx < 4; idx++ {
		if s.r[i][idx] == s.r[j][idx] {
			continue
		}
		return s.r[i][idx] < s.r[j][idx]
	}

	return false
}

func (s *sortImpl) Swap(i, j int) {
	s.r[i], s.r[j] = s.r[j], s.r[i]
}

func (s *sortImpl) Len() int {
	return len(s.r)
}

/*
	IO
*/

type Input struct {
	target int
	arr    []int
}

func ReadInput() (res *Input) {
	res = &Input{}

	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	n, _ := strconv.Atoi(scanner.Text())

	scanner.Scan()
	res.target, _ = strconv.Atoi(scanner.Text())

	res.arr = make([]int, n)

	scanner.Scan()
	nums := strings.Split(scanner.Text(), " ")

	if n == 0 {
		return
	}

	for idx, it := range nums {
		res.arr[idx], _ = strconv.Atoi(it)
	}

	return
}

func WriteResult(res [][4]int) {
	writer := bufio.NewWriter(os.Stdout)

	writer.WriteString(strconv.Itoa(len(res)))
	writer.WriteString("\n")

	for _, it := range res {
		for idx := range it {
			writer.WriteString(strconv.Itoa(it[idx]) + " ")
		}
		writer.WriteString("\n")
	}

	writer.Flush()
}
