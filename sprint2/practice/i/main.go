package main

import (
	"bufio"
	"errors"
	"os"
	"strconv"
	"strings"
)

func main() {
	input := ReadInput()

	q := NewQeue(input.c)

	writer := bufio.NewWriter(os.Stdout)

	for _, it := range input.commands {
		command := it[0]
		switch command {
		case "push":
			arg, _ := strconv.Atoi(it[1])
			err := q.Push(arg)
			if err != nil {
				writer.WriteString("error")
				writer.WriteString("\n")
			}
		case "pop":
			r, e := q.Pop()
			if e != nil {
				writer.WriteString("None")
				writer.WriteString("\n")
			} else {
				writer.WriteString(strconv.Itoa(r))
				writer.WriteString("\n")
			}
		case "peek":
			r, e := q.Peek()
			if e != nil {
				writer.WriteString("None")
				writer.WriteString("\n")
			} else {
				writer.WriteString(strconv.Itoa(r))
				writer.WriteString("\n")
			}
		case "size":
			writer.WriteString(strconv.Itoa(q.Size()))
			writer.WriteString("\n")
		default:
			panic("WTF!!!!")
		}
	}

	writer.Flush()
}

/*
*********************************************************
	Reading imput
*/

type Input struct {
	n        int
	c        int
	commands [][]string
}

func ReadInput() (res Input) {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	res.n, _ = strconv.Atoi(scanner.Text())

	scanner.Scan()
	res.c, _ = strconv.Atoi(scanner.Text())

	res.commands = make([][]string, res.n)
	for i := 0; i < res.n; i++ {
		scanner.Scan()
		res.commands[i] = strings.Split(scanner.Text(), " ")
	}

	return res
}

/*
*********************************************************
	Qeue impl
*/

type Qeue interface {
	Push(x int) error
	Pop() (int, error)
	Peek() (int, error)
	Size() int
}

type SizedQeue struct {
	array []int

	capacity int
	size     int

	head int
	tail int
}

func NewQeue(capacity int) Qeue {
	arr := make([]int, capacity)
	return &SizedQeue{
		array: arr,

		capacity: capacity,
		size:     0,

		head: 0,
		tail: 0,
	}
}

func (q *SizedQeue) Push(x int) error {
	if q.size == q.capacity {
		return errors.New("error")
	}

	q.size += 1
	q.array[q.tail] = x
	q.tail = (q.tail + 1) % q.capacity

	return nil
}

func (q *SizedQeue) Pop() (int, error) {
	if q.size == 0 {
		return 0, errors.New("error")
	}

	result := q.array[q.head]

	q.size -= 1
	q.head = (q.head + 1) % q.capacity

	return result, nil
}

func (q *SizedQeue) Peek() (int, error) {
	if q.size == 0 {
		return 0, errors.New("error")
	}

	return q.array[q.head], nil
}

func (q *SizedQeue) Size() int {
	return q.size
}
