package main

import (
	"bufio"
	"fmt"
	"os"
	"unicode"
)

func main() {
	input := readInput()

	result := isPallindrom(input)

	if result {
		fmt.Print("True")
	} else {
		fmt.Print("False")
	}
}

func readInput() (res string) {

	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	res = scanner.Text()

	return //"A man, a plan, a canal: Panama"
}

func isPallindrom(str string) bool {
	runes := []rune(str)
	bCounter := 0
	eCounter := len(str) - 1

	for bCounter < eCounter {

		if !isComparable(runes[bCounter]) {
			bCounter++
			continue
		}

		if !isComparable(runes[eCounter]) {
			eCounter--
			continue
		}

		if unicode.ToLower(runes[bCounter]) != unicode.ToLower(runes[eCounter]) {
			return false
		}

		bCounter++
		eCounter--
	}

	return true
}

func isComparable(r rune) bool {
	return unicode.IsDigit(r) || unicode.IsLetter(r)
}
