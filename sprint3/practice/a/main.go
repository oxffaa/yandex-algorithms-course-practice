package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	var n int
	fmt.Scanf("%v", &n)

	writer := bufio.NewWriter(os.Stdout)

	GenerateAllCorrectBracketSequences(n, "", 0, 0, writer)

	writer.Flush()
}

func GenerateAllCorrectBracketSequences(n int, s string, l, r int, w *bufio.Writer) {
	if l == n && r == n {
		w.WriteString(s)
		w.WriteString("\n")
	} else {
		if l < n {
			GenerateAllCorrectBracketSequences(n, s+"(", l+1, r, w)
		}
		if l > r {
			GenerateAllCorrectBracketSequences(n, s+")", l, r+1, w)
		}
	}
}
