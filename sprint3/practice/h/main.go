package main

import (
	"bufio"
	"os"
	"sort"
	"strings"
)

func main() {
	in := ReadInput()

	sort.Sort(in)

	writer := bufio.NewWriter(os.Stdout)
	for _, it := range in.data {
		writer.WriteString(it)
	}
	writer.Flush()
}

type Input struct {
	data []string
}

func ReadInput() (res *Input) {
	res = &Input{}

	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()

	scanner.Scan()
	line := scanner.Text()
	numbers := strings.Split(line, " ")

	res.data = make([]string, len(numbers))
	for idx, it := range numbers {
		res.data[idx] = it
	}

	return
}

func (in *Input) Len() int {
	return len(in.data)
}

func (in *Input) Less(i, j int) bool {
	first, second := in.data[i], in.data[j]
	firstLen, secondLen := len(first), len(second)

	if firstLen == secondLen {
		return first > second
	} else {
		first, second = first+second, second+first
		return first > second
	}
}

func (in *Input) Swap(i, j int) {
	in.data[i], in.data[j] = in.data[j], in.data[i]
}
