package main

import (
	"fmt"

	"github.com/STollenaar/AdventOfCode/internal"
)

type point struct{ x, y int }

func main() {
	lines := internal.Reader()

	var corners []point
	isCorner := make(map[point]bool)
	for y, line := range lines {
		for x, c := range line {
			if c == '#' {
				p := point{x, y}
				corners = append(corners, p)
				isCorner[p] = true
			}
		}
	}

	aligned, all := countSquares(corners, isCorner)
	fmt.Printf("Part 1: %d\n", aligned)
	fmt.Printf("Part 2: %d\n", all)
}

func countSquares(corners []point, isCorner map[point]bool) (aligned, all int) {
	for _, a := range corners {
		for _, b := range corners {
			if a == b {
				continue
			}
			dx, dy := b.x-a.x, b.y-a.y
			// Rotate the side vector (dx, dy) by 90 degrees: (-dy, dx).
			c := point{b.x - dy, b.y + dx}
			d := point{a.x - dy, a.y + dx}
			if isCorner[c] && isCorner[d] {
				all++
				if dx == 0 || dy == 0 {
					aligned++
				}
			}
		}
	}
	return aligned / 4, all / 4
}
