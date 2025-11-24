package main

import (
	"bufio"
	"errors"
	"os"
	"strconv"
	"strings"
)

func main() {
	stack := NewStackMax()
	commands := ReadInput()

	writer := bufio.NewWriter(os.Stdout)

	for _, it := range commands {
		command := it[0]
		if command == "push" {
			arg, _ := strconv.Atoi(it[1])
			stack.Push(arg)
		} else if command == "pop" {
			_, e := stack.Pop()
			if e != nil {
				writer.WriteString(e.Error())
				writer.WriteString("\n")
			}
		} else if command == "get_max" {
			r, e := stack.Max()
			if e != nil {
				writer.WriteString(e.Error())
				writer.WriteString("\n")
			} else {
				writer.WriteString(strconv.Itoa(r))
				writer.WriteString("\n")
			}
		} else {
			panic("WTF!!!!")
		}
	}

	writer.Flush()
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

type element struct {
	value int
	max   int
}

type StackMaxEffective struct {
	array []element
}

func NewStackMax() *StackMaxEffective {
	arr := make([]element, 0, 100000)
	return &StackMaxEffective{
		array: arr,
	}
}

func (stack *StackMaxEffective) Push(x int) {
	var el element = element{
		value: x,
		max:   x,
	}

	if len(stack.array) > 0 {
		top := stack.array[len(stack.array)-1]
		if top.max > x {
			el.max = top.max
		}
	}

	stack.array = append(stack.array, el)
}

func (stack *StackMaxEffective) Pop() (int, error) {
	if len(stack.array) == 0 {
		return 0, errors.New("error")
	}

	result := stack.array[len(stack.array)-1]
	stack.array = stack.array[:len(stack.array)-1]
	return result.value, nil
}

func (stack *StackMaxEffective) Max() (int, error) {
	if len(stack.array) == 0 {
		return 0, errors.New("None")
	}

	result := stack.array[len(stack.array)-1]

	return result.max, nil
}
