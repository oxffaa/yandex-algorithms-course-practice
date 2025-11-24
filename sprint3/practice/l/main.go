package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	input := ReadInput()

	first := FindDayWithEnoughtMoney(input.savings, 0, len(input.savings), input.price)
	second := FindDayWithEnoughtMoney(input.savings, first, len(input.savings), input.price*2)

	fmt.Printf("%v %v", first, second)
}

func FindDayWithEnoughtMoney(savings []int, low, high int, amount int) int {
	if low >= len(savings) {
		return -1
	}
	if low > high {
		return low + 1
	}

	middle := low + (high-low)/2

	if amount <= savings[middle] {
		return FindDayWithEnoughtMoney(savings, low, middle-1, amount)
	}

	return FindDayWithEnoughtMoney(savings, middle+1, high, amount)
}

/*
*********************************************************
	Reading imput
*/

type Input struct {
	savings []int
	price   int
}

func ReadInput() (res Input) {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, math.MaxInt32), math.MaxInt32)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	n, _ := strconv.Atoi(scanner.Text())

	scanner.Scan()
	savings := strings.Split(scanner.Text(), " ")

	res.savings = make([]int, n)
	for idx, it := range savings {
		res.savings[idx], _ = strconv.Atoi(it)
	}

	scanner.Scan()
	res.price, _ = strconv.Atoi(scanner.Text())

	return res
}
