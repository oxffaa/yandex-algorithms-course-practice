package main

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	stack := NewStackMax()
	commands := ReadInput()

	for _, it := range commands {
		command := it[0]
		if command == "push" {
			arg, _ := strconv.Atoi(it[1])
			stack.Push(arg)
		} else if command == "pop" {
			_, e := stack.Pop()
			if e != nil {
				fmt.Println(e)
			}
		} else if command == "get_max" {
			r, e := stack.Max()
			if e != nil {
				fmt.Println(e)
			} else {
				fmt.Println(r)
			}
		} else {
			panic("WTF!!!!")
		}
	}
}

func ReadInput() [][]string {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	n, _ := strconv.Atoi(scanner.Text())

	res := make([][]string, n)
	for i := 0; i < n; i++ {
		scanner.Scan()
		res[i] = strings.Split(scanner.Text(), " ")
	}

	return res
}

/*
*********************************************************
	Stack impl
*/

type Stack interface {
	Push(x int)
	Pop() int
	Max() int
}

type StackMax struct {
	array []int
}

func NewStackMax() *StackMax {
	arr := make([]int, 0, 10000)
	return &StackMax{
		array: arr,
	}
}

func (stack *StackMax) Push(x int) {
	stack.array = append(stack.array, x)
}

func (stack *StackMax) Pop() (int, error) {
	if len(stack.array) == 0 {
		return 0, errors.New("error")
	}

	result := stack.array[len(stack.array)-1]
	stack.array = stack.array[:len(stack.array)-1]
	return result, nil
}

func (stack *StackMax) Max() (int, error) {
	if len(stack.array) == 0 {
		return 0, errors.New("None")
	}
	res := math.MinInt32

	for _, it := range stack.array {
		if it > res {
			res = it
		}
	}

	return res, nil
}
