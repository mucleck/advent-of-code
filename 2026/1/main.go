package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type comparador func(a, b int) bool

func main() {
	f, err := os.ReadFile("input")
	if err != nil {
		panic("no file")
	}

	results := make(map[int]int)

	var n strings.Builder
	for _, c := range f {
		if c != '\n' {
			n.WriteByte(c)
			continue
		}

		num, err := strconv.Atoi(n.String())
		if err != nil {
			panic("not a number smh????")
		}

		results[num] += 1
		n.Reset()
	}

	mayorque := comparador(func(a, b int) bool {
		return a > b
	})

	menorque := comparador(func(a, b int) bool {
		return a < b
	})

	first, second, third := getNCompared(results, mayorque)
	fmt.Println(first * second * third)
	first, second, third = getNCompared(results, menorque)
	fmt.Println(first * second * third)
}

func getNCompared(m map[int]int, compara comparador) (first, second, third int) {
	for k, v := range m {
		if m[first] == 0 || compara(v, m[first]) {
			third = second
			second = first
			first = k
			continue
		}

		if m[second] == 0 || compara(v, m[second]) {
			third = second
			second = k
			continue
		}

		if m[third] == 0 || compara(v, m[third]) {
			third = k
		}
	}
	return
}
