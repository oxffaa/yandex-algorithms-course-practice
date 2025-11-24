package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	a, b := ReadInput()

	res := Equal(a, b)

	if res {
		fmt.Println("YES")
	} else {
		fmt.Println("NO")
	}
}

func Equal(a, b string) bool {
	la, lb := len(a), len(b)
	if la != lb {
		return false
	}

	dict := make(map[byte]byte)
	mapped := make(map[byte]bool)
	for i := 0; i < la; i++ {
		ra, rb := a[i], b[i]

		ch, ok := dict[ra]
		if ok {
			if ch != rb {
				return false
			}
		} else {
			_, ok = mapped[rb]
			if ok {
				return false
			}

			dict[ra] = rb
			mapped[rb] = true
		}
	}

	return true
}

/*
	IO
*/

func ReadInput() (a, b string) {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 20000000), 20000000)
	scanner.Split(bufio.ScanLines)

	scanner.Scan()
	a = scanner.Text()

	scanner.Scan()
	b = scanner.Text()

	return
}
