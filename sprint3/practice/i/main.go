package main

import (
	"bufio"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	k, visitors := ReadInput()

	top := CalculateHouses(k, visitors)

	writer := bufio.NewWriter(os.Stdout)

	for _, it := range top {
		writer.WriteString(strconv.Itoa(it))
		writer.WriteString(" ")
	}

	writer.Flush()
}

func CalculateHouses(k int, visitors []int) (res []int) {
	counter := make(map[int]int)

	for _, it := range visitors {
		counter[it] += 1
	}

	sw := &sortWrapper{
		data: make([]pair, 0, len(counter)),
	}
	for id := range counter {
		sw.data = append(sw.data, pair{
			id,
			counter[id],
		})
	}

	sort.Sort(sw)

	res = make([]int, k)
	for i := 0; i < k; i++ {
		res[i] = sw.data[i].id
	}

	return
}

type pair struct {
	id, count int
}

type sortWrapper struct {
	data []pair
}

func (sw *sortWrapper) Len() int {
	return len(sw.data)
}

func (sw *sortWrapper) Less(i, j int) bool {
	if sw.data[i].count == sw.data[j].count {
		return sw.data[i].id < sw.data[j].id
	}

	return sw.data[i].count > sw.data[j].count
}

func (sw *sortWrapper) Swap(i, j int) {
	sw.data[i], sw.data[j] = sw.data[j], sw.data[i]
}

// read input

func ReadInput() (k int, visitors []int) {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	n, _ := strconv.Atoi(scanner.Text())

	visitors = make([]int, n)

	scanner.Scan()
	arr := strings.Split(scanner.Text(), " ")
	for idx, it := range arr {
		visitors[idx], _ = strconv.Atoi(it)
	}

	scanner.Scan()
	k, _ = strconv.Atoi(scanner.Text())

	return
}
