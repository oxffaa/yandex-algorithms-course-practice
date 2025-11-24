package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func main() {
	numbers := ReadInput()

	writer := bufio.NewWriter(os.Stdout)

	Sort(numbers, writer)

	writer.Flush()
}

func ReadInput() []int {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	n, _ := strconv.Atoi(scanner.Text())

	scanner.Scan()
	numbers := strings.Split(scanner.Text(), " ")

	result := make([]int, n)
	for i := 0; i < n; i++ {
		result[i], _ = strconv.Atoi(numbers[i])
	}

	return result
}

func Sort(n []int, w *bufio.Writer) {
	l := len(n)
	k := 0
	changed := false

	for i := 0; i < l; i++ {
		for j := 0; j < l-1; j++ {
			if n[j] > n[j+1] {
				n[j], n[j+1] = n[j+1], n[j]
				changed = true
			}
		}

		if changed {
			for ii := 0; ii < l; ii++ {
				w.WriteString(strconv.Itoa(n[ii]) + " ")
			}
			w.WriteString("\n")
			changed = false
			k++
		}
	}

	if k == 0 {
		for i := 0; i < l; i++ {
			w.WriteString(strconv.Itoa(n[i]) + " ")
		}
	}
}
