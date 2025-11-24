/*
	https://contest.yandex.ru/contest/24414/run-report/67993722/
	Akulyakov AA, cohort 24
	sprint 4, task a
	- build index:
		computational complexity(cpu): O(n*k), n - documents count, k - average words count per document
		spatial complexity(mem): O(q*n), q - unique words count, n - documents count
	- proccess queries
		computational complexity(cpu):
			O(n*k + 5n), n - queries count, k - average words count per query
				if k >> 5 then O(n*k)
				if k ~ 5 then O(n)
		spatial complexity(mem): O(n), n - documents count
*/

package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func main() {
	//initialize io
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)
	writer := bufio.NewWriter(os.Stdout)

	// read docs count
	scanner.Scan()
	documentsCount, _ := strconv.Atoi(scanner.Text())

	// build index
	index := make(map[string]map[int]int)
	for i := 0; i < documentsCount; i++ {
		scanner.Scan()
		doc := strings.Split(scanner.Text(), " ")
		for _, it := range doc {
			data, ok := index[it]

			if !ok {
				data = make(map[int]int)
				index[it] = data
			}

			count, ok := data[i]
			if !ok {
				data[i] = 1
			} else {
				data[i] = count + 1
			}
		}
	}

	// read query count
	scanner.Scan()
	queryCount, _ := strconv.Atoi(scanner.Text())

	// proccess query
	for i := 0; i < queryCount; i++ {

		// read query
		scanner.Scan()
		query := strings.Split(scanner.Text(), " ")

		// hash set for controlling words unique
		querySet := make(map[string]bool)

		// rating counter
		result := make(map[int]int)

		// for each word in query
		for _, it := range query {

			// check what word in query should be unique
			_, ok := querySet[it]
			if ok {
				continue
			}
			querySet[it] = true

			// get docs with word entry and calculate docs rating
			data, ok := index[it]
			if ok {
				for k, v := range data {
					result[k] += v
				}
			}
		}

		// take top 5 max rated result
		top := takeTop(result, 5)
		for _, id := range top {
			writer.WriteString(strconv.Itoa(id + 1))
			writer.WriteString(" ")
		}
		writer.WriteString("\n")
	}

	writer.Flush()
}

/*********************************************************
  Utility
*/

func takeTop(ratedDocs map[int]int, k int) (res []int) {
	// correct result count if rated docs is not enough
	docsCount := len(ratedDocs)
	if docsCount < k {
		k = docsCount
	}

	res = make([]int, 0, k)

	// take max rated docs k times
	for i := 0; i < k; i++ {
		// find max rated doc
		maxId, maxRate := -1, -1

		for id, rate := range ratedDocs {
			if isMore(maxId, maxRate, id, rate) {
				maxId, maxRate = id, rate
			}
		}

		delete(ratedDocs, maxId)
		res = append(res, maxId)
	}

	return
}

// comparator for rated docs
func isMore(maxId, maxRate int, id, rate int) bool {
	if rate == maxRate {
		return id < maxId
	}

	return rate > maxRate
}
