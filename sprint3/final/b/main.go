/*
	https://contest.yandex.ru/contest/23815/run-report/67624638/
	Akulyakov AA, cohort 24
	sprint 3, task b
	computational complexity(cpu): O(n log n)
	spatial complexity(mem): O(1)
	notes: inplace quick sort implementation base on lomuto partitioning
*/

package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func main() {
	resultTable := ReadInput()

	QuickSort(resultTable)

	WriteResult(resultTable)
}

type Participant struct {
	login   string
	solved  int
	penalty int
}

func QuickSort(arr []*Participant) {
	if len(arr) < 2 {
		return
	}

	pivotIndex := partition(arr)

	QuickSort(arr[:pivotIndex])
	QuickSort(arr[pivotIndex+1:])
}

func partition(arr []*Participant) (pivotIndex int) {
	start, end := 0, len(arr)-1
	pivot := arr[end]

	pivotIndex = start
	for i := start; i < end; i++ {
		if needSwap(arr[i], pivot) {
			arr[pivotIndex], arr[i] = arr[i], arr[pivotIndex]
			pivotIndex++
		}
	}

	arr[pivotIndex], arr[end] = arr[end], arr[pivotIndex]

	return
}

func needSwap(lo, ro *Participant) bool {
	if lo.solved == ro.solved {
		if lo.penalty == ro.penalty {
			return lo.login <= ro.login
		} else {
			return lo.penalty < ro.penalty
		}
	} else {
		return lo.solved > ro.solved
	}
}

/*
	IO
*/

func ReadInput() (res []*Participant) {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	n, _ := strconv.Atoi(scanner.Text())

	res = make([]*Participant, n)

	for i := 0; i < n; i++ {
		scanner.Scan()
		values := strings.Split(scanner.Text(), " ")

		solved, _ := strconv.Atoi(values[1])
		penalty, _ := strconv.Atoi(values[2])

		res[i] = &Participant{
			login:   values[0],
			solved:  solved,
			penalty: penalty,
		}
	}

	return
}

func WriteResult(res []*Participant) {
	writer := bufio.NewWriter(os.Stdout)

	for _, it := range res {
		writer.WriteString(it.login)
		writer.WriteString("\n")
	}

	writer.Flush()
}
