package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

func main() {
	num := readInput()

	result := factorize(num)

	for _, it := range result {
		fmt.Printf("%v ", it)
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

func factorize(num int) []int {
	result := make([]int, 0, 12)

	for i := 2; i <= int(math.Sqrt(float64(num))); i++ {
		for num%i == 0 {
			result = append(result, i)
			num = num / i
		}
	}

	if num != 1 {
		result = append(result, num)
	}

	return result
}
