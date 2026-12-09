package main

import (
	"fmt"
	"os"
	"strings"
)

type Punto struct {
	x, y int
}

func main() {
	f, err := os.ReadFile("input")
	if err != nil {
		panic(err)
	}

	mapilla := make(map[Punto]struct{}, 0)
	var cuadrados int

	filas := strings.Split(string(f), "\n")

	for i, fila := range filas {
		for j, c := range fila {
			if c == '#' {
				p := Punto{
					x: i,
					y: j,
				}
				mapilla[p] = struct{}{}
			}
		}
	}

	for p := range mapilla {
		for i := range len(filas[0]) {
			if i == 0 {
				continue
			}
			s := Punto{
				x: p.x + i,
				y: p.y + i,
			}
			if _, ok := mapilla[s]; ok {
				if _, ok := mapilla[Punto{x: p.x, y: s.y}]; !ok {
					continue
				}
				if _, ok := mapilla[Punto{x: s.x, y: p.y}]; !ok {
					continue
				}

				cuadrados++
			}
		}
	}

	fmt.Println("resultaddo")
	fmt.Println(cuadrados)
}
