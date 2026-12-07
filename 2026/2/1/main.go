package main

import (
	"fmt"
	"os"
)

func main() {
	clock := map[byte]int{
		'r': 1,
		'o': 2,
		'y': 3,
		'g': 4,
		'b': 5,
		'v': 6,
	}

	distance := 0
	currentPos := 1

	f, _ := os.ReadFile("input")
	for _, c := range f {
		if c == '\n' {
			continue
		}
		if clock[c] == currentPos {
			distance += 6
			currentPos = clock[c]
			continue
		}

		if currentPos > clock[c] {
			distance += (7 - currentPos) + clock[c] - clock['r']
			currentPos = clock[c]
			continue
		}

		distance += clock[c] - currentPos
		currentPos = clock[c]
	}
	fmt.Println(distance)
}
