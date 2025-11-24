package main

import (
	"bufio"
	"errors"
	"os"
	"strconv"
	"strings"
)

func main() {
	q := NewQeue()

	writer := bufio.NewWriter(os.Stdout)
	commands := ReadInput()

	for _, it := range commands {
		command := it[0]
		switch command {
		case "put":
			arg, _ := strconv.Atoi(it[1])
			q.Put(arg)
		case "get":
			r, e := q.Get()
			if e != nil {
				writer.WriteString(e.Error())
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
	Qeue impl
*/

type Qeue interface {
	Put(x int)
	Get() (int, error)
	Size() int
}

type node struct {
	val  int
	next *node
}

type SizedQeue struct {
	size int

	head *node
	tail *node
}

func NewQeue() Qeue {
	return &SizedQeue{
		size: 0,

		head: nil,
		tail: nil,
	}
}

func (q *SizedQeue) Put(x int) {
	newNode := &node{
		val:  x,
		next: nil,
	}

	if q.size == 0 {
		q.tail = newNode
		q.head = q.tail
	} else {
		q.tail.next = newNode
		q.tail = newNode
	}

	q.size += 1
}

func (q *SizedQeue) Get() (int, error) {
	if q.size == 0 {
		return 0, errors.New("error")
	}

	res := q.head.val
	if q.head == q.tail {
		q.head = nil
		q.tail = nil
	} else {
		q.head = q.head.next
	}

	q.size -= 1

	return res, nil
}

func (q *SizedQeue) Size() int {
	return q.size
}
