package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	counter := make([]*string, 123987123)

	rand.Seed(int64(time.Millisecond))

	for {
		str := GenerateString()
		hash := Hash(str)

		if counter[hash] != nil && str != *counter[hash] {
			fmt.Printf("%v\n", str)
			fmt.Printf("%v\n", *counter[hash])

			return
		} else {
			counter[hash] = &str
		}
	}
}

func Hash(str string) (res int) {
	const a, m = 1000, 123987123
	res = 0

	for _, ch := range str {
		res *= a
		res += int(ch)
		res %= m
	}

	return
}

func GenerateString() string {
	const letterBytes = "abcdefghijklmnopqrstuvwxyz"
	const maxLen = 20

	n := 0
	for n == 0 {
		n = rand.Int() % maxLen
	}

	res := make([]byte, n)
	for idx := range res {
		res[idx] = letterBytes[rand.Int()%len(letterBytes)]
	}

	return string(res)
}
