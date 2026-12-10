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
	var cuadrados, cuadrados2 int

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
		for i := range len(filas[0]) - p.x {
			if i == 0 {
				continue
			}

			s := Punto{
				x: p.x + i,
				y: p.y + i,
			}

			if !existe(mapilla, s) || !existe(mapilla, Punto{x: p.x, y: s.y}) || !existe(mapilla, Punto{x: s.x, y: p.y}) {
				continue
			}

			cuadrados++
		}
	}

	for a := range mapilla {
		for i := range len(filas[0]) - a.x {
			if i == 0 { // ugly  ahh code
				continue
			}

			s := Punto{x: a.x + i, y: a.y + i}

			if existe(mapilla, s) && existe(mapilla, Punto{x: a.x, y: s.y}) && existe(mapilla, Punto{x: s.x, y: a.y}) {
				cuadrados2++
			}

			// estamos iterando en y aqui por lo que vamos a movernos a la derecha a ver si encontramos
			// un #
			for j := range len(filas[0]) {
				if j == 0 {
					continue
				}

				b := Punto{x: a.x + i, y: a.y + j}
				c := Punto{x: a.x + j, y: a.y - i}
				d := Punto{x: b.x + j, y: b.y - i}

				if !existe(mapilla, b) || !existe(mapilla, c) || !existe(mapilla, d) {
					continue
				}

				cuadrados2++
			}
		}
	}

	fmt.Println("resultado")
	fmt.Println(cuadrados)
	fmt.Println(cuadrados2)
}

func existe(m map[Punto]struct{}, p Punto) bool {
	_, ok := m[p]
	return ok
}
