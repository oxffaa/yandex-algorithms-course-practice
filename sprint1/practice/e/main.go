package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	input := readInput()

	w, l := findLongestWord(input)

	fmt.Printf("%v\n%v", w, l)
}

type Input struct {
	l    int
	data []string
}

func readInput() (res *Input) {
	res = &Input{}

	//fmt.Scanf("%v", &res.l)

	res.data = make([]string, res.l)

	//file, _ := os.Open("big-input")
	//defer file.Close()

	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 211100), 211100)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	res.l, _ = strconv.Atoi(scanner.Text())

	scanner.Scan()
	line := scanner.Text()
	res.data = strings.Split(line, " ")

	return
}

func findLongestWord(in *Input) (string, int) {
	maxLen := 0
	maxWord := ""

	for _, w := range in.data {
		curLen := len(w)
		if curLen > maxLen {
			maxLen = curLen
			maxWord = w
		}
	}

	return maxWord, maxLen
}
