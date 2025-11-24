package main

import "reflect"

func merge_sort(arr []int, lf int, rg int) {
	slice := arr[lf:rg]
	sl := len(slice)

	if sl < 2 {
		return
	}

	mid := sl / 2

	left := slice[0:mid]
	merge_sort(left, 0, len(left))

	right := slice[mid:]
	merge_sort(right, 0, len(right))

	merged := merge(arr, lf, mid, rg)

	for i := 0; i < len(merged); i++ {
		arr[lf+i] = merged[i]
	}
}

func merge(arr []int, left int, mid int, right int) (result []int) {
	result = make([]int, right-left)

	leftArray, rightArray := arr[left:mid], arr[mid:right]
	li, ri, k := 0, 0, 0
	ll, rl := len(leftArray), len(rightArray)

	for ; li < ll && ri < rl; k++ {
		if leftArray[li] < rightArray[ri] {
			result[k] = leftArray[li]
			li++
		} else {
			result[k] = rightArray[ri]
			ri++
		}
	}

	for ; li < ll; li++ {
		result[k] = leftArray[li]
		k++
	}

	for ; ri < rl; ri++ {
		result[k] = rightArray[ri]
		k++
	}

	return
}

func main() {
	a := []int{1, 4, 9, 2, 10, 11}
	b := merge(a, 0, 3, 6)
	expected := []int{1, 2, 4, 9, 10, 11}
	if !reflect.DeepEqual(b, expected) {
		panic("WA. Merge")
	}

	c := []int{1, 4, 2, 10, 1, 2}
	merge_sort(c, 0, 6)
	expected = []int{1, 1, 2, 2, 4, 10}
	if !reflect.DeepEqual(c, expected) {
		panic("WA. MergeSort")
	}
}
