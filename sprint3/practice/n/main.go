package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func main() {
	flowerbeds := ReadInput()

	result := MergeAndSort(flowerbeds)

	writer := bufio.NewWriter(os.Stdout)
	for _, it := range result {
		writer.WriteString(strconv.Itoa(it.start))
		writer.WriteString(" ")
		writer.WriteString(strconv.Itoa(it.end))
		writer.WriteString("\n")
	}
	writer.Flush()
}

func MergeAndSort(flbds []*Flowerbed) []*Flowerbed {
	currentLen := len(flbds)
	if currentLen == 1 {
		return flbds
	}

	middle := currentLen / 2

	left := MergeAndSort(flbds[0:middle])
	right := MergeAndSort(flbds[middle:currentLen])

	ll, lr := len(left), len(right)

	result := make([]*Flowerbed, 0, ll+lr)

	il, ir := 0, 0
	var current *Flowerbed = nil
	for il < ll && ir < lr {
		var it *Flowerbed = nil
		if IsLessOrEqual(left[il], right[ir]) {
			it = left[il]
			il++
		} else {
			it = right[ir]
			ir++
		}

		if current == nil {
			current = it
			continue
		} else if NeedMerge(current, it) {
			current = Merge(current, it)
			continue
		} else {
			result = append(result, current)
			current = it
		}
	}

	for il < ll {
		it := left[il]
		il++

		if current == nil {
			current = it
			continue
		} else if NeedMerge(current, it) {
			current = Merge(current, it)
			continue
		} else {
			result = append(result, current)
			current = it
		}
	}

	for ir < lr {
		it := right[ir]
		ir++

		if current == nil {
			current = it
			continue
		} else if NeedMerge(current, it) {
			current = Merge(current, it)
			continue
		} else {
			result = append(result, current)
			current = it
		}
	}

	result = append(result, current)

	return result
}

type Flowerbed struct {
	start int
	end   int
}

func IsLessOrEqual(l, r *Flowerbed) bool {
	if l.start == r.start {
		return l.end <= r.end
	} else {
		return l.start < r.start
	}
}

func NeedMerge(l, r *Flowerbed) bool {
	return l.end >= r.start
}

func Merge(l, r *Flowerbed) *Flowerbed {
	res := &Flowerbed{}

	if l.start < r.start {
		res.start = l.start
	} else {
		res.start = r.start
	}

	if l.end > r.end {
		res.end = l.end
	} else {
		res.end = r.end
	}

	return res
}

// read input

func ReadInput() (res []*Flowerbed) {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	n, _ := strconv.Atoi(scanner.Text())

	res = make([]*Flowerbed, n)
	for i := 0; i < n; i++ {
		scanner.Scan()
		values := strings.Split(scanner.Text(), " ")
		res[i] = &Flowerbed{}
		res[i].start, _ = strconv.Atoi(values[0])
		res[i].end, _ = strconv.Atoi(values[1])
	}

	return
}
