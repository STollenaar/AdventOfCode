package main

import (
	"fmt"
	"slices"

	"github.com/STollenaar/AdventOfCode/internal"
)

type coord = internal.Coord

func main() {
	total1, total2 := 1, 1
	for _, block := range internal.SplitBlocks(internal.Reader()) {
		grid, robots, shelters := parse(block)
		total1 *= solve(&grid, robots, shelters)
		total2 *= solveTogether(&grid, robots, shelters)
	}
	fmt.Printf("Part 1: %d\n", total1)
	fmt.Printf("Part 2: %d\n", total2)
}

// parse reads one grid. Robot and shelter cells are replaced by ".".
func parse(lines []string) (grid internal.Grid[string], robots, shelters []coord) {
	grid = internal.NewGrid(lines)
	robots, shelters = grid.FindAll("@"), grid.FindAll("S")
	for _, c := range append(slices.Clone(robots), shelters...) {
		grid.Rows[c.Y][c.X] = "."
	}
	return grid, robots, shelters
}

func solve(grid *internal.Grid[string], robots, shelters []coord) int {
	taken := make([]bool, len(shelters))
	totalSteps := 0
	for _, robot := range robots {
		dist := grid.Distances(".", robot)
		best := -1
		for i, s := range shelters {
			d, ok := dist[s]
			if !taken[i] && ok && (best == -1 || d < dist[shelters[best]]) {
				best = i
			}
		}
		if best == -1 {
			panic(fmt.Sprintf("robot at %v cannot reach a free shelter", robot))
		}
		taken[best] = true
		totalSteps += dist[shelters[best]]
	}
	return totalSteps
}

func solveTogether(grid *internal.Grid[string], robots, shelters []coord) int {
	toShelter := grid.Distances(".", shelters...)
	h := func(state []coord) (m int) {
		for _, p := range state {
			m = max(m, toShelter[p])
		}
		return m
	}
	width := len(grid.Rows[0])
	key := func(state []coord) string {
		b := make([]byte, 0, 2*len(state))
		for _, p := range state {
			i := p.Y*width + p.X
			b = append(b, byte(i>>8), byte(i))
		}
		return string(b)
	}
	next := func(state []coord) (states [][]coord) {
		for _, d := range internal.Directions4 {
			states = append(states, move(grid, state, d))
		}
		return states
	}
	done := func(state []coord) bool { return h(state) == 0 }

	steps, ok := internal.AStar(robots, key, next, h, done)
	if !ok {
		panic("robots can never all reach a shelter together")
	}
	return steps
}

// move applies one move in direction d to every robot.
func move(grid *internal.Grid[string], state []coord, d coord) []coord {
	moved := slices.Clone(state)
	for i, p := range state {
		if n := p.Add(d); grid.Rows[n.Y][n.X] == "." {
			moved[i] = n
		}
	}
	return moved
}
