package main

import (
	"bufio"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	childrens, cookies := ReadInput()

	satisfiedKids := CalculateSatisfiedKids(childrens, cookies)

	writer := bufio.NewWriter(os.Stdout)

	writer.WriteString(strconv.Itoa(satisfiedKids))
	writer.WriteString("\n")

	writer.Flush()
}

func CalculateSatisfiedKids(childrens, cookies []int) (result int) {
	sort.Ints(childrens)
	sort.Ints(cookies)

	for co, ch := 0, 0; co < len(cookies) && ch < len(childrens); co++ {
		if cookies[co] >= childrens[ch] {
			result++
			ch++
		}
	}

	return
}

// read input

func ReadInput() (childrens []int, cookies []int) {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	n, _ := strconv.Atoi(scanner.Text())

	childrens = make([]int, n)

	scanner.Scan()
	arr := strings.Split(scanner.Text(), " ")
	for idx, it := range arr {
		childrens[idx], _ = strconv.Atoi(it)
	}

	scanner.Scan()
	n, _ = strconv.Atoi(scanner.Text())

	cookies = make([]int, n)

	scanner.Scan()
	arr = strings.Split(scanner.Text(), " ")
	for idx, it := range arr {
		cookies[idx], _ = strconv.Atoi(it)
	}

	return
}
