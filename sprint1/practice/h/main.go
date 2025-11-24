package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	a, b := readInput()

	r := binarySum([]rune(a), []rune(b))

	fmt.Print(r)
}

func readInput() (a, b string) {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	a = scanner.Text()

	scanner.Scan()
	b = scanner.Text()

	return
}

func binarySum(a, b []rune) string {
	var current string
	addition := false
	maxLen := getMaxLen(a, b)
	result := ""

	for i := 1; i <= maxLen; i++ {
		current, addition = sum(getDigit(a, i), getDigit(b, i), addition)
		result = current + result
	}

	if addition {
		result = "1" + result
	}

	return result
}

func getMaxLen(a, b []rune) int {
	lenA := len(a)
	lenB := len(b)

	if lenA > lenB {
		return lenA
	} else {
		return lenB
	}
}

func getDigit(num []rune, idx int) rune {
	len := len(num)
	if len-idx >= 0 {
		return num[len-idx]
	} else {
		return '0'
	}
}

func sum(a, b rune, add bool) (r string, o bool) {
	if a == '0' && b == '0' {
		if add {
			return "1", false
		} else {
			return "0", false
		}
	} else if a == '1' && b == '1' {
		if add {
			return "1", true
		} else {
			return "0", true
		}
	} else { // if a == '1' || b == '1'
		if add {
			return "0", true
		} else {
			return "1", false
		}
	}
}
