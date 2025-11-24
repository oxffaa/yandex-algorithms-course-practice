package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
)

func main() {
	stack := NewStack()

	sequence := ReadInput()

	for _, it := range sequence {
		if IsOpen(it) {
			stack.Push(it)
		} else {
			r, e := stack.Pop()
			if e != nil || !IsPair(r, it) {
				fmt.Println("False")
				return
			}
		}
	}

	if stack.Len() == 0 {
		fmt.Println("True")
	} else {
		fmt.Println("False")
	}
}

func IsOpen(r rune) bool {
	return r == '(' || r == '[' || r == '{'
}

func IsPair(o rune, c rune) bool {
	return (o == '(' && c == ')') ||
		(o == '[' && c == ']') ||
		(o == '{' && c == '}')
}

/*
*********************************************************
	Stack impl
*/

func ReadInput() string {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	return scanner.Text()
}

type Stack struct {
	array []rune
}

func NewStack() *Stack {
	arr := make([]rune, 0, 10000)
	return &Stack{
		array: arr,
	}
}

func (stack *Stack) Push(x rune) {
	stack.array = append(stack.array, x)
}

func (stack *Stack) Pop() (rune, error) {
	if len(stack.array) == 0 {
		return 0, errors.New("error")
	}

	result := stack.array[len(stack.array)-1]
	stack.array = stack.array[:len(stack.array)-1]
	return result, nil
}

func (stack *Stack) Peel() (rune, error) {
	if len(stack.array) == 0 {
		return 0, errors.New("error")
	}

	result := stack.array[len(stack.array)-1]
	return result, nil
}

func (stack *Stack) Len() int {
	return len(stack.array)
}
