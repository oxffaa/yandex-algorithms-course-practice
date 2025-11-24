/*
	https://contest.yandex.ru/contest/22450/run-report/66560792/
	Akulyakov AA, cohort 24
	sprint 1, task b
*/

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	// read k
	scanner.Scan()
	k, _ := strconv.Atoi(scanner.Text())

	// read trainer state and count keys
	var keys [10]int
	for i := 0; i < 4; i++ {
		scanner.Scan()
		line := scanner.Text()
		for _, it := range line {
			if it == '.' {
				continue
			}

			keys[it-'0'] += 1
		}
	}

	can_press_together := k * 2
	score := 0

	// calculate score
	for _, it := range keys {
		if it <= can_press_together && it != 0 {
			score++
		}
	}

	fmt.Println(score)
}
