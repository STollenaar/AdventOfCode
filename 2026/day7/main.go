package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/STollenaar/AdventOfCode/internal"
)

const eps = 1e-9

// equation is sum(coef[node] * pos(node)) = rhs, for x and y at once.
type equation struct {
	coef map[string]float64
	rhs  [2]float64
}

func main() {
	var eqs []equation

	// "A is at x,y"          ->  A          = (x,y)
	// "A is +dx,-dy from B"  ->  A - B      = (dx,dy)
	// "A is between B and C" ->  2A - B - C = 0
	for _, line := range internal.Reader() {
		f := strings.Fields(line)
		eq := equation{coef: make(map[string]float64)}
		switch f[2] {
		case "at":
			eq.coef[f[0]] += 1
			eq.rhs = parsePair(f[3])
		case "between":
			eq.coef[f[0]] += 2
			eq.coef[f[3]] -= 1
			eq.coef[f[5]] -= 1
		default:
			eq.coef[f[0]] += 1
			eq.coef[f[4]] -= 1
			eq.rhs = parsePair(f[2])
		}
		eqs = append(eqs, eq)
	}

	pos := solve(eqs)
	fmt.Printf("Part 1: %d,%d\n", int(pos["SHOVEL"][0]), int(pos["SHOVEL"][1]))
	fmt.Printf("Part 2: %d,%d\n", int(pos["X"][0]), int(pos["X"][1]))
}

func parsePair(s string) (p [2]float64) {
	fmt.Sscanf(s, "%f,%f", &p[0], &p[1])
	return p
}

func solve(eqs []equation) map[string][2]float64 {
	index := make(map[string]int)
	var names []string
	for _, eq := range eqs {
		for n := range eq.coef {
			if _, ok := index[n]; !ok {
				index[n] = len(names)
				names = append(names, n)
			}
		}
	}

	// Augmented matrix: one column per node, then the x and y right-hand sides.
	n := len(names)
	m := make([][]float64, len(eqs))
	for r, eq := range eqs {
		m[r] = make([]float64, n+2)
		for name, c := range eq.coef {
			m[r][index[name]] = c
		}
		m[r][n], m[r][n+1] = eq.rhs[0], eq.rhs[1]
	}

	pivotRow := make(map[int]int) // column -> row holding its pivot
	row := 0
	for col := 0; col < n && row < len(m); col++ {
		best := row
		for r := row + 1; r < len(m); r++ {
			if math.Abs(m[r][col]) > math.Abs(m[best][col]) {
				best = r
			}
		}
		if math.Abs(m[best][col]) < eps {
			continue // free column: nothing constrains this node on its own
		}
		m[row], m[best] = m[best], m[row]

		pv := m[row][col]
		for c := range m[row] {
			m[row][c] /= pv
		}
		for r := range m {
			if f := m[r][col]; r != row && f != 0 {
				for c := range m[r] {
					m[r][c] -= f * m[row][c]
				}
			}
		}
		pivotRow[col] = row
		row++
	}

	// Leftover rows are 0 = rhs; a non-zero rhs means definitions disagree.
	for r := row; r < len(m); r++ {
		if math.Abs(m[r][n]) > eps || math.Abs(m[r][n+1]) > eps {
			fmt.Println("warning: input has contradicting definitions")
			break
		}
	}

	pos := make(map[string][2]float64)
	for col, r := range pivotRow {
		determined := true
		for c := range n {
			if c != col && math.Abs(m[r][c]) > eps {
				determined = false
				break
			}
		}
		if determined {
			pos[names[col]] = [2]float64{m[r][n], m[r][n+1]}
		}
	}
	return pos
}
