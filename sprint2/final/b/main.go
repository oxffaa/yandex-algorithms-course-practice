/*
	https://contest.yandex.ru/contest/22781/run-report/66725618/
	Akulyakov AA, cohort 24
	sprint 2, task b
	notes: implented stack based calculator
	computational complexity(cpu): O(n)
	spatial complexity(mem): O(1)
*/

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
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	expression := strings.Split(scanner.Text(), " ")
	stack := NewStack()

	for _, it := range expression {
		num, err := strconv.Atoi(it)
		if err != nil {
			stack.Push(num)
		} else {
			op1, _ := stack.Pop()
			op2, _ := stack.Pop()

			switch it {
			case "+":
				stack.Push(op2 + op1)
			case "-":
				stack.Push(op2 - op1)
			case "*":
				stack.Push(op2 * op1)
			case "/":
				// emulating math correct integer dividing
				stack.Push(int(math.Floor(float64(op2) / float64(op1))))
			default:
				panic("oops!")
			}
		}
	}

	result, _ := stack.Pop()
	fmt.Printf("%v\n", result)
}

/*
*********************************************************
	Stack impl
*/

type Stack interface {
	Push(x int)
	Pop() (int, error)
	Size() int
}

type SimpleStack struct {
	array []int
}

func NewStack() Stack {
	arr := make([]int, 0, 10)
	return &SimpleStack{
		array: arr,
	}
}

func (stack *SimpleStack) Push(x int) {
	stack.array = append(stack.array, x)
}

func (stack *SimpleStack) Pop() (int, error) {
	if len(stack.array) == 0 {
		return 0, errors.New("error")
	}

	result := stack.array[len(stack.array)-1]
	stack.array = stack.array[:len(stack.array)-1]
	return result, nil
}

func (stack *SimpleStack) Size() int {
	return len(stack.array)
}
