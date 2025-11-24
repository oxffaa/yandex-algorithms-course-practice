/*
	https://contest.yandex.ru/contest/23815/run-report/67528952/
	Akulyakov AA, cohort 24
	sprint 3, task a
	computational complexity(cpu): O(log n)
	spatial complexity(mem): O(1)
	notes:
		binary search implementation in sorted array with random shift.
		idea based on fact that if divide array on two parts, one of parts will be sorted
*/

package main

func brokenSearch(arr []int, k int) int {
	start, end := 0, len(arr)-1
	for start <= end {
		mid := (start + end) / 2

		if arr[mid] == k {
			return mid
		}

		// right half is sorted
		if arr[mid] < arr[end] {
			// k on sorted half
			if arr[mid] < k && k <= arr[end] {
				start = mid + 1
			} else {
				end = mid - 1
			}
		} else { // left half is sorted
			// k on sorted half
			if arr[start] <= k && k < arr[mid] {
				end = mid - 1
			} else {
				start = mid + 1
			}
		}
	}

	return -1
}
