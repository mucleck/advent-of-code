package main

import (
	"fmt"
	"os"
)

func main() {
	reversedClock := map[int]byte{
		1: 'r',
		2: 'o',
		3: 'y',
		4: 'g',
		5: 'b',
		6: 'v',
	}

	counter := map[byte]int{
		'r': 0,
		'o': 0,
		'y': 0,
		'g': 0,
		'b': 0,
		'v': 0,
	}

	distance := 0
	cP := 1

	f, _ := os.ReadFile("input")
	for _, c := range f {
		if c == '\n' {
			continue
		}
		counter[c]++
	}

outer:
	for range len(f) {
		if counter[reversedClock[cP]] > 0 {
			fmt.Println("mas seis")
			distance += 6
			counter[reversedClock[cP]]--
			continue outer
		}

	inner:
		for i := 5; i >= 1; i-- {
			check := mod(i+cP, 6)
			if check == 0 {
				check = 6
			}
			if counter[reversedClock[check]] == 0 {
				continue inner
			}

			distance += i
			cP = check
			counter[reversedClock[check]]--
			continue outer
		}
	}
}

func mod(a, b int) int {
	return ((a % b) + b) % b
}
