package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/STollenaar/AdventOfCode/internal"
)

func main() {
	adj := make(map[string][]string)

	for _, line := range internal.Reader() {
		id, conn, _ := strings.Cut(line, "-")
		for _, c := range strings.Split(conn, ",") {
			adj[id] = append(adj[id], c)
			adj[c] = append(adj[c], id)
		}
	}

	grid := buildGrid(adj)

	fmt.Printf("Part 1: %s\n", grid.GetUnsafeColumn(len(grid.Rows)/2, len(grid.Rows[0])/2))

	placed, ok := translate(&grid, []pin{{"1", 47, 30}, {"2", 29, 59}, {"3", 56, 35}})
	if !ok {
		panic("no rotation/flip of the grid fits all pins")
	}

	a, b := find(placed, "2026")
	fmt.Printf("Part 2: %d,%d\n", a, b)
}

type pin struct {
	id   string
	x, y int
}

func translate(grid *internal.Grid[string], pins []pin) (*internal.Grid[string], bool) {
	oriented := grid
	for i := range 8 {
		if i == 4 {
			oriented = oriented.FlipHorizontal()
		}
		if dx, dy, ok := fitPins(oriented, pins); ok {
			var out internal.Grid[string]
			for y, row := range oriented.Rows {
				for x, id := range row {
					out.SetSafeColumn(id, x+dx, y+dy)
				}
			}
			return &out, true
		}
		oriented = oriented.Rotate90()
	}
	return nil, false
}

func fitPins(grid *internal.Grid[string], pins []pin) (dx, dy int, ok bool) {
	for i, p := range pins {
		x, y := find(grid, p.id)
		if i == 0 {
			dx, dy = p.x-x, p.y-y
		} else if p.x-x != dx || p.y-y != dy {
			return 0, 0, false
		}
	}
	return dx, dy, true
}

func find(grid *internal.Grid[string], id string) (int, int) {
	for y, row := range grid.Rows {
		if x := slices.Index(row, id); x >= 0 {
			return x, y
		}
	}
	return -1, -1
}

func buildGrid(adj map[string][]string) (grid internal.Grid[string]) {
	placed := make(map[string]bool)
	place := func(id string, x, y int) {
		grid.SetSafeColumn(id, x, y)
		placed[id] = true
	}

	for id, neigh := range adj {
		if len(neigh) == 2 {
			place(id, 0, 0)
			break
		}
	}

	for y := 0; y < len(grid.Rows); y++ {
		for x := 0; x < len(grid.Rows[y]); x++ {
			next := slices.DeleteFunc(slices.Clone(adj[grid.Rows[y][x]]), func(n string) bool { return placed[n] })
			slices.SortFunc(next, func(a, b string) int { return len(adj[a]) - len(adj[b]) })
			if len(next) == 2 {
				place(next[0], x+1, y)
				next = next[1:]
			}
			if len(next) == 1 {
				place(next[0], x, y+1)
			}
		}
	}
	return grid
}
