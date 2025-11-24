/*
	https://contest.yandex.ru/contest/24414/run-report/67984924/
	Akulyakov AA, cohort 24
	sprint 4, task b
	notes: dead simple implementation for hash table with kvp reusing for reducing memory traffic
	computational complexity(cpu): O(1) per operation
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
	// initialise io
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)
	writer := bufio.NewWriter(os.Stdout)

	// read command count
	scanner.Scan()
	commandCount, _ := strconv.Atoi(scanner.Text())

	// initialize hash table
	ht := NewHashTable()

	// initialize command handlers and mapping commands to handlers
	// ty for advice <3
	type CommandHandler func(k, v int)
	commandOutputDecorator := func(method func(k int) (int, error)) CommandHandler {
		return func(k, _ int) {
			result, err := method(k)

			if err != nil {
				writer.WriteString(err.Error())
			} else {
				writer.WriteString(strconv.Itoa(result))
			}
			writer.WriteString("\n")
		}
	}
	command2handlers := map[string]CommandHandler{
		"put":    ht.Put,
		"get":    commandOutputDecorator(ht.Get),
		"delete": commandOutputDecorator(ht.Delete),
	}

	// loop over commands
	for i := 0; i < commandCount; i++ {
		// read command
		scanner.Scan()
		command := strings.Split(scanner.Text(), " ")

		// try find handler
		handler, ok := command2handlers[command[0]]

		if !ok {
			panic("Oooops!")
		}

		// parse args for command
		k, _ := strconv.Atoi(command[1])
		var v int = 0
		if len(command) == 3 {
			v, _ = strconv.Atoi(command[2])
		}

		// handle command
		handler(k, v)
	}

	writer.Flush()
}

/*
*********************************************************
	Hash table impl
*/

type HashTable interface {
	Put(k, v int)
	Get(k int) (v int, err error)
	Delete(k int) (v int, err error)
}

type hashTable struct {
	buckets []*kvp

	capacity int

	freeListHead *kvp
}

type kvp struct {
	key, value int
	next       *kvp
}

func NewHashTable() HashTable {
	const capacity = 187751
	return &hashTable{
		buckets: make([]*kvp, capacity),

		capacity: capacity,

		freeListHead: nil,
	}
}

func (ht *hashTable) Put(k, v int) {
	bucketIdx, _, current := ht.locate(k)

	if current != nil {
		// update if already exist
		current.value = v
		return
	}

	// insert
	newKvp := ht.addKvp(k, v)
	newKvp.next = ht.buckets[bucketIdx]
	ht.buckets[bucketIdx] = newKvp
}

func (ht *hashTable) Get(k int) (v int, err error) {
	v, err = 0, errors.New("None")

	_, _, current := ht.locate(k)

	if current != nil {
		return current.value, nil
	}

	return
}

func (ht *hashTable) Delete(k int) (v int, err error) {
	v, err = 0, errors.New("None")

	bucketIdx, prev, current := ht.locate(k)

	if current == nil {
		return
	}

	v = current.value

	if prev == nil {
		ht.buckets[bucketIdx] = current.next
	} else {
		prev.next = current.next
	}

	// add deleted to free list
	current.next = ht.freeListHead
	ht.freeListHead = current

	current.key = 0
	current.value = 0

	return
}

func hash(k int) int {
	// cheat =)
	// k is integer already and k is unique identifier of employee
	// so we can use k as a hash directly
	// NOT FOR REAL PROJECT
	return k
}

// try find / calculate key location
func (ht *hashTable) locate(k int) (bucket int, previous, current *kvp) {
	bucket = hash(k) % ht.capacity
	previous = nil
	current = ht.buckets[bucket]

	for {
		if current == nil {
			return
		}

		if current.key == k {
			return
		}

		previous = current
		current = current.next
	}
}

// add new kvp
func (ht *hashTable) addKvp(k, v int) (result *kvp) {

	// check free list for reuse kvp
	if ht.freeListHead != nil {
		result = ht.freeListHead
		ht.freeListHead = ht.freeListHead.next
	} else {
		// create new
		result = &kvp{}
	}

	result.key = k
	result.value = v
	result.next = nil

	return
}
