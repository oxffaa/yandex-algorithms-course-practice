package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func main() {
	writer := bufio.NewWriter(os.Stdout)
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	n, m := 0, 0

	scanner.Scan()
	n, _ = strconv.Atoi(scanner.Text())

	scanner.Scan()
	m, _ = strconv.Atoi(scanner.Text())

	matrix := make([][]string, n)
	for i := 0; i < n; i++ {
		scanner.Scan()
		matrix[i] = strings.Split(scanner.Text(), " ")
	}

	for j := 0; j < m; j++ {
		for i := 0; i < n; i++ {
			writer.WriteString(matrix[i][j] + " ")
		}
		writer.WriteString("\n")
	}

	writer.Flush()
}
