package main

import (
	"bufio"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	k, houses := ReadInput()

	count := CalculateHouses(k, houses)

	writer := bufio.NewWriter(os.Stdout)

	writer.WriteString(strconv.Itoa(count))
	writer.WriteString("\n")

	writer.Flush()
}

func CalculateHouses(k int, houses []int) (res int) {
	sort.Ints(houses)

	res = 0
	for idx := 0; idx < len(houses); idx++ {
		k -= houses[idx]
		if k < 0 {
			break
		}
		res++
	}

	return
}

// read input

func ReadInput() (k int, houses []int) {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	data := strings.Split(scanner.Text(), " ")
	n, _ := strconv.Atoi(data[0])
	k, _ = strconv.Atoi(data[1])

	houses = make([]int, n)

	scanner.Scan()
	arr := strings.Split(scanner.Text(), " ")
	for idx, it := range arr {
		houses[idx], _ = strconv.Atoi(it)
	}

	return
}
