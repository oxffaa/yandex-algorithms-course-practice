package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	num := readInput()

	result := isPowerOf4(num)
	if result {
		fmt.Print("True")
	} else {
		fmt.Print("False")
	}
}

func readInput() (res int) {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	res, _ = strconv.Atoi(scanner.Text())
	return
}

func isPowerOf4(num int) bool {
	current := num
	for current%4 == 0 {
		current = current / 4.0
	}

	if current == 1.0 {
		return true
	} else {
		return false
	}
}
