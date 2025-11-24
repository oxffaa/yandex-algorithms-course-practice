package main

import (
	"bufio"
	"os"
	"strconv"
)

func main() {
	input := ReadInput()

	result := Unique(input)

	WriteResult(result)
}

func Unique(input []string) (res []string) {
	res = make([]string, 0, len(input))
	counter := make(map[string]bool)

	for _, it := range input {
		_, contains := counter[it]

		if contains {
			continue
		}

		counter[it] = true
		res = append(res, it)
	}

	return
}

/*
	IO
*/

func ReadInput() (res []string) {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	n, _ := strconv.Atoi(scanner.Text())

	res = make([]string, n)

	for i := 0; i < n; i++ {
		scanner.Scan()
		res[i] = scanner.Text()
	}

	return
}

func WriteResult(res []string) {
	writer := bufio.NewWriter(os.Stdout)

	for _, it := range res {
		writer.WriteString(it)
		writer.WriteString("\n")
	}

	writer.Flush()
}
