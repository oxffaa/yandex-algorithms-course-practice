package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func main() {
	arr := ReadInput()

	sorted := sort(arr)

	writer := bufio.NewWriter(os.Stdout)
	for _, it := range sorted {
		writer.WriteString(strconv.Itoa(it))
		writer.WriteString(" ")
	}

	writer.Flush()
}

func sort(arr []int) (result []int) {
	counter := make([]int, 3)

	for _, it := range arr {
		counter[it]++
	}

	result = make([]int, 0, len(arr))
	for v, c := range counter {
		for i := 0; i < c; i++ {
			result = append(result, v)
		}
	}

	return result
}

// read input

func ReadInput() (result []int) {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 2000000), 2000000)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	n, _ := strconv.Atoi(scanner.Text())

	result = make([]int, n)

	if n == 0 {
		return
	}

	scanner.Scan()
	arr := strings.Split(scanner.Text(), " ")
	for idx, it := range arr {
		result[idx], _ = strconv.Atoi(it)
	}

	return
}
