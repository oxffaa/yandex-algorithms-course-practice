package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	sub, str := ReadInput()

	r := Find(sub, str)

	if r {
		fmt.Println("True")
	} else {
		fmt.Println("False")
	}
}

func Find(sub, str string) bool {
	if len(sub) == 0 {
		return true
	}

	j := 0

	for i := 0; i < len(str); i++ {
		if str[i] == sub[j] {
			j++
			if j >= len(sub) {
				return true
			}
		}
	}

	return false
}

// read input

func ReadInput() (sub string, str string) {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 150000), 150000)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	sub = scanner.Text()

	scanner.Scan()
	str = scanner.Text()

	return
}
