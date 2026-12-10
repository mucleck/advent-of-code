package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	f, err := os.ReadFile("input2")
	if err != nil {
		panic(err)
	}

	var result int

	instructions := strings.SplitSeq(string(f), "\n")
	for w := range instructions {
		result += procesWord(w)
	}
	fmt.Println(result)

	fmt.Println(procesWord("o??v???y"))
}

func procesWord(w string) (moves int) {
outer:
	for i := 1; i <= len(w); i++ {
		patron := make(map[int]byte, i)

		for j := 0; j < len(w); j++ {
			if w[j] == '?' {
				continue
			}

			pos := j % i

			if v, ok := patron[pos]; ok && w[j] != v {
				continue outer
			}

			patron[pos] = w[j]
		}

		return i
	}

	return moves
}
