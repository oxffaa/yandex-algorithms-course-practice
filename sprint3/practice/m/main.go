package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	north, south := ReadInput()

	median := FindMedian(north, south)

	fmt.Printf("%v\n", median)
}

func FindMedian(north, south []int) float32 {
	ll := len(north) + len(south)
	even := ll%2 == 0
	k := ll / 2
	if !even {
		k++
	}

	return find(north, south, k, even)
}

func find(north, south []int, k int, even bool) float32 {
	if len(north) == 0 {
		return median(south, k, even)
	}
	if len(south) == 0 {
		return median(north, k, even)
	}

	if k == 1 {
		if even {
			f, s := selectNumbers(north, south)

			return (float32(f) + float32(s)) / 2
		}

		return float32(min(north[0], south[0]))
	}

	i := min(len(north), k/2)
	j := min(len(south), k/2)
	if north[i-1] > south[j-1] {
		return find(north, south[j:], k-j, even)
	} else {
		return find(north[i:], south, k-i, even)
	}
}

func median(data []int, k int, even bool) float32 {
	if even {
		return (float32(data[k]) + float32(data[k-1])) / 2
	}

	return float32(data[k-1])
}

func selectNumbers(north, south []int) (f, s int) {
	d := make([]int, 0, 4)

	d = append(d, north[0])
	d = append(d, south[0])

	if len(north) > 1 {
		d = append(d, north[1])
	}
	if len(south) > 1 {
		d = append(d, south[1])
	}

	sort.Ints(d)

	return d[0], d[1]
}

func min(x, y int) int {
	if x < y {
		return x
	}

	return y
}

// read input

func ReadInput() (north, south []int) {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	n, _ := strconv.Atoi(scanner.Text())

	scanner.Scan()
	m, _ := strconv.Atoi(scanner.Text())

	north = make([]int, n)
	south = make([]int, m)

	scanner.Scan()
	arr := strings.Split(scanner.Text(), " ")
	for idx, it := range arr {
		north[idx], _ = strconv.Atoi(it)
	}

	scanner.Scan()
	arr = strings.Split(scanner.Text(), " ")
	for idx, it := range arr {
		south[idx], _ = strconv.Atoi(it)
	}

	return
}
