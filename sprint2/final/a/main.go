/*
	https://contest.yandex.ru/contest/22781/run-report/66723782/
	Akulyakov AA, cohort 24
	sprint 2, task a
	notes: deque implementation based on circle buffer and 2 pointers(head and tail)
	computational complexity(cpu): O(1) for all available operations
	spatial complexity(mem): O(n)
*/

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

	d := NewDeqeue(input.c)

	writer := bufio.NewWriter(os.Stdout)

	for _, it := range input.commands {
		var err error = nil
		var result int = 0
		var needPrintResult bool = false

		command := it[0]
		switch command {
		case "push_back":
			arg, _ := strconv.Atoi(it[1])
			err = d.PushBack(arg)
		case "push_front":
			arg, _ := strconv.Atoi(it[1])
			err = d.PushFront(arg)
		case "pop_back":
			result, err = d.PopBack()
			needPrintResult = true
		case "pop_front":
			result, err = d.PopFront()
			needPrintResult = true
		default:
			panic("Oooops!!!!")
		}

		if err != nil {
			WriteLine(writer, err.Error())
		} else if needPrintResult {
			WriteLine(writer, strconv.Itoa(result))
		}
	}

	writer.Flush()
}

/*
*********************************************************
	Utility
*/

func WriteLine(w *bufio.Writer, str string) {
	w.WriteString(str)
	w.WriteString("\n")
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
	Deque impl
*/

type Deque interface {
	PushBack(x int) error
	PushFront(x int) error
	PopBack() (int, error)
	PopFront() (int, error)
}

type SizedDeque struct {
	array []int

	capacity int
	size     int

	head int
	tail int
}

func NewDeqeue(capacity int) Deque {
	arr := make([]int, capacity)
	return &SizedDeque{
		array: arr,

		capacity: capacity,
		size:     0,

		head: capacity - 1,
		tail: 0,
	}
}

func (d *SizedDeque) PushBack(x int) error {
	if d.size == d.capacity {
		return errors.New("error")
	}

	d.array[d.tail] = x
	d.tail = calculateIndex(d.tail+1, d.capacity)
	d.size += 1

	return nil
}

func (d *SizedDeque) PushFront(x int) error {
	if d.size == d.capacity {
		return errors.New("error")
	}

	d.array[d.head] = x
	d.head = calculateIndex(d.head-1, d.capacity)
	d.size += 1

	return nil
}

func (d *SizedDeque) PopBack() (int, error) {
	if d.size == 0 {
		return 0, errors.New("error")
	}

	d.size -= 1
	d.tail = calculateIndex(d.tail-1, d.capacity)

	return d.array[d.tail], nil
}

func (d *SizedDeque) PopFront() (int, error) {
	if d.size == 0 {
		return 0, errors.New("error")
	}

	d.size -= 1
	d.head = calculateIndex(d.head+1, d.capacity)

	return d.array[d.head], nil
}

func calculateIndex(idx, capacity int) (res int) {
	res = idx

	if res < 0 {
		res = capacity + res // equal capacity - |res|
	} else if res >= capacity {
		res = res % capacity
	}

	return
}
