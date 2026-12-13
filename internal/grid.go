package internal

import (
	"fmt"
	"slices"
	"strings"
)

// Row is one horizontal line of a Grid. Index into it with x.
type Row[T comparable] []T

// Grid is a generic 2D grid stored as rows: Rows[y][x].
// y grows downwards, x grows to the right. Rows may have different lengths.
//
// Naming conventions used by the methods:
//   - "Column" means a single cell at (x, y), not a whole column.
//   - "Unsafe" methods index directly and panic when out of range.
//   - "Safe" methods grow the grid (with the empty value) so the index exists.
//
// The empty value (see SetEmpty) is used to pad new cells and is treated as
// "nothing here" by GetHeight.
type Grid[T comparable] struct {
	Rows  []Row[T]
	empty T
}

// AddUnsafeToColumn appends object to the end of row `row` (adds a cell on the right).
// Panics if the row does not exist.
func (g *Grid[T]) AddUnsafeToColumn(object T, row int) bool {
	g.Rows[row] = append(g.Rows[row], object)
	return true
}

// ShiftUnsafeToColumn inserts object at the start of row `row` (adds a cell on the left,
// moving the rest of the row one to the right). Panics if the row does not exist.
func (g *Grid[T]) ShiftUnsafeToColumn(object T, row int) bool {
	g.Rows[row] = append([]T{object}, g.Rows[row]...)
	return true
}

// AddSafeToColumn is AddUnsafeToColumn, but first creates the row if it does not exist yet.
func (g *Grid[T]) AddSafeToColumn(object T, row int) bool {
	g.GetSafeRow(row)
	g.AddUnsafeToColumn(object, row)
	return true
}

// ShiftSafeToColumn is ShiftUnsafeToColumn, but first creates the row if it does not exist yet.
func (g *Grid[T]) ShiftSafeToColumn(object T, row int) bool {
	g.GetSafeRow(row)
	g.ShiftUnsafeToColumn(object, row)
	return true
}

// SetUnsafeColumn sets the cell at (x, y) to object. Panics if out of range.
func (g *Grid[T]) SetUnsafeColumn(object T, x, y int) bool {
	g.Rows[y][x] = object
	return true
}

// SetSafeColumn sets the cell at (x, y) to object, growing the grid first
// (rows and empty cells) so that (x, y) exists.
func (g *Grid[T]) SetSafeColumn(object T, x, y int) bool {
	g.GetSafeColumn(x, y)
	g.GetSafeRow(y)[x] = object
	return true
}

// AddRow appends a row to the bottom of the grid.
func (g *Grid[T]) AddRow(row Row[T]) bool {
	g.Rows = append(g.Rows, row)
	return true
}

// ShiftRow inserts a row at the top of the grid (all existing rows move down one y).
func (g *Grid[T]) ShiftRow(row Row[T]) bool {
	g.Rows = append([]Row[T]{row}, g.Rows...)
	return true
}

// GetUnsafeRow returns row y. Panics if it does not exist.
func (g *Grid[T]) GetUnsafeRow(y int) Row[T] {
	return g.Rows[y]
}

// GetSafeRow returns row y, creating it if needed:
//   - y beyond the bottom: empty rows are appended until row y exists.
//   - y < 0: a single empty row is inserted at the top and that row is returned
//     (note: only one row is added, regardless of how negative y is).
func (g *Grid[T]) GetSafeRow(y int) Row[T] {
	if y < 0 {
		g.ShiftRow(Row[T]{})
		return g.Rows[0]
	}
	for len(g.Rows) <= y {
		g.AddRow(Row[T]{})
	}
	return g.Rows[y]
}

// GetUnsafeColumn returns the cell at (x, y). Panics if out of range.
func (g *Grid[T]) GetUnsafeColumn(x, y int) T {
	return g.GetUnsafeRow(y)[x]
}

// GetSafeColumn returns the cell at (x, y). If the row or cell does not exist
// yet, the grid is grown (via GetSafeRow and padding with the empty value)
// so it does. Note: this mutates the grid. Panics for a negative x.
func (g *Grid[T]) GetSafeColumn(x, y int) T {
	for len(g.GetSafeRow(y)) <= x {
		g.AddUnsafeToColumn(g.empty, y)
	}
	return g.GetSafeRow(y)[x]
}

// GetHeight scans column x from the top (y = 0) downwards and returns the y of
// the first cell that is not the empty value, i.e. the top-most filled cell.
// Returns the last row index if the whole column is empty.
// Useful for "falling blocks" style puzzles.
func (g *Grid[T]) GetHeight(x int) int {
	for y := range g.Rows {
		if g.GetSafeColumn(x, y) != g.empty {
			return y
		}
	}
	return len(g.Rows) - 1
}

// SetEmpty sets the value that means "nothing here"; it is used to pad cells
// created by the Safe methods and by GetHeight.
func (g *Grid[T]) SetEmpty(in T) {
	g.empty = in
}

// Print writes the grid to stdout, one row per line, with no separators.
func (g *Grid[T]) Print() {
	for _, row := range g.Rows {
		for _, c := range row {
			fmt.Print(c)
		}
		fmt.Println()
	}
}

// Copy returns a deep copy of the rows so the copy can be changed independently.
// Note: the empty value is not copied; call SetEmpty on the copy if you need it.
func (g *Grid[T]) Copy() *Grid[T] {
	var duplicate Grid[T]

	for i := range g.Rows {
		row := make([]T, len(g.Rows[i]))
		copy(row, g.Rows[i])
		duplicate.AddRow(row)
	}
	return &duplicate
}

// Rotate90 returns a new grid rotated 90 degrees clockwise.
// The width is taken from the first row, so the grid should be rectangular.
func (g *Grid[T]) Rotate90() *Grid[T] {
	rotated := Grid[T]{empty: g.empty}
	for x := 0; x < len(g.Rows[0]); x++ {
		newRow := Row[T]{}
		for y := len(g.Rows) - 1; y >= 0; y-- {
			newRow = append(newRow, g.GetSafeColumn(x, y))
		}
		rotated.AddRow(newRow)
	}
	return &rotated
}

// FlipHorizontal returns a new grid mirrored left-to-right (each row reversed).
func (g *Grid[T]) FlipHorizontal() *Grid[T] {
	flipped := g.Copy()
	for y := range flipped.Rows {
		slices.Reverse(flipped.Rows[y])
	}
	return flipped
}

// FlipVertical returns a new grid mirrored top-to-bottom (row order reversed).
// The rows themselves are shared with the original, not copied.
func (g *Grid[T]) FlipVertical() *Grid[T] {
	flipped := Grid[T]{empty: g.empty}
	for y := len(g.Rows) - 1; y >= 0; y-- {
		flipped.AddRow(g.Rows[y])
	}
	return &flipped
}

// FloodFill starts at (x, y) and replaces every cell equal to target that is
// connected to it (up/down/left/right) with replacement, like a paint bucket.
// Does nothing if the start cell is not target. Never goes below x or y = 0,
// but can grow the grid to the right/bottom through GetSafeColumn.
func (g *Grid[T]) FloodFill(x, y int, target, replacement T) {
	if g.GetSafeColumn(x, y) != target || target == replacement {
		return
	}
	var stack []Point[int]
	stack = append(stack, Point[int]{X: x, Y: y})

	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if g.GetSafeColumn(p.X, p.Y) == target {
			g.SetSafeColumn(replacement, p.X, p.Y)

			for _, d := range [][]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
				nx, ny := p.X+d[0], p.Y+d[1]
				if nx >= 0 && ny >= 0 {
					stack = append(stack, Point[int]{X: nx, Y: ny})
				}
			}
		}
	}
}

// BFS does a breadth-first search from (startX, startY) to (endX, endY),
// moving up/down/left/right only onto cells equal to walkable.
// Returns the number of steps of the shortest path, or -1 if unreachable.
// The start cell itself does not need to be walkable.
func (g *Grid[T]) BFS(startX, startY, endX, endY int, walkable T) int {
	type Node struct {
		x, y, dist int
	}

	queue := []Node{{x: startX, y: startY, dist: 0}}
	visited := make(map[string]bool)
	key := func(x, y int) string { return fmt.Sprintf("%d,%d", x, y) }

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		if node.x == endX && node.y == endY {
			return node.dist
		}

		if visited[key(node.x, node.y)] {
			continue
		}
		visited[key(node.x, node.y)] = true

		for _, d := range [][]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
			nx, ny := node.x+d[0], node.y+d[1]
			if nx >= 0 && ny >= 0 && g.GetSafeColumn(nx, ny) == walkable {
				queue = append(queue, Node{x: nx, y: ny, dist: node.dist + 1})
			}
		}
	}
	return -1
}

// DrawLine sets every cell on the straight line from (x1, y1) to (x2, y2),
// both ends included, to symbol (Bresenham's line algorithm). Works for
// horizontal, vertical and diagonal lines and grows the grid as needed.
func (g *Grid[T]) DrawLine(x1, y1, x2, y2 int, symbol T) {
	dx := abs(x2 - x1)
	dy := abs(y2 - y1)
	sx := -1
	if x1 < x2 {
		sx = 1
	}
	sy := -1
	if y1 < y2 {
		sy = 1
	}
	err := dx - dy

	for {
		g.SetSafeColumn(symbol, x1, y1)
		if x1 == x2 && y1 == y2 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x1 += sx
		}
		if e2 < dx {
			err += dx
			y1 += sy
		}
	}
}

// ShiftRowsDown moves every row down by one; the bottom row wraps around to the top.
func (g *Grid[T]) ShiftRowsDown() {
	last := g.Rows[len(g.Rows)-1]
	copy(g.Rows[1:], g.Rows[:len(g.Rows)-1])
	g.Rows[0] = last
}

// ShiftColumnsRight moves every cell one to the right within its row; the
// last cell of each row wraps around to the start.
func (g *Grid[T]) ShiftColumnsRight() {
	for y := range g.Rows {
		last := g.Rows[y][len(g.Rows[y])-1]
		copy(g.Rows[y][1:], g.Rows[y][:len(g.Rows[y])-1])
		g.Rows[y][0] = last
	}
}

// GetAdjacent returns the 4 orthogonal neighbours of (x, y), keyed by
// direction: "u" (up), "b" (below/down), "l" (left), "r" (right).
// Neighbours outside the grid are left out of the map.
func (g *Grid[T]) GetAdjacent(x, y int) (adj map[string]T) {
	adj = make(map[string]T)
	// Check up
	if y-1 >= 0 {
		rows := g.Rows[y-1]
		adj["u"] = rows[x]
	}
	// Check left and right
	rows := g.Rows[y]
	if x-1 >= 0 {
		adj["l"] = rows[x-1]
	}
	if x+1 < len(rows) {
		adj["r"] = rows[x+1]
	}
	// Check bottom
	if y+1 < len(g.Rows) {
		adj["b"] = g.Rows[y+1][x]
	}
	return
}

// GetNeighbours returns all 8 surrounding cells of (x, y) (orthogonal and
// diagonal), keyed by direction: "u", "b", "l", "r", "ul", "ur", "bl", "br"
// (u = up, b = below/down, l = left, r = right).
// Neighbours outside the grid are left out of the map.
func (g *Grid[T]) GetNeighbours(x, y int) (adj map[string]T) {
	adj = make(map[string]T)
	// Check top-left, top, top-right
	if y-1 >= 0 {
		rows := g.Rows[y-1]
		adj["u"] = rows[x]
		if x-1 >= 0 {
			adj["ul"] = rows[x-1]
		}
		if x+1 < len(rows) {
			adj["ur"] = rows[x+1]
		}
	}
	// Check left and right
	rows := g.Rows[y]
	if x-1 >= 0 {
		adj["l"] = rows[x-1]
	}
	if x+1 < len(rows) {
		adj["r"] = rows[x+1]
	}
	// Check bottom-left, bottom, bottom-right
	if y+1 < len(g.Rows) {
		rows := g.Rows[y+1]
		adj["b"] = rows[x]
		if x-1 >= 0 {
			adj["bl"] = rows[x-1]
		}
		if x+1 < len(rows) {
			adj["br"] = rows[x+1]
		}
	}
	return
}

// NewGrid builds a grid with one cell per character of each line.
func NewGrid(lines []string) (g Grid[string]) {
	for _, line := range lines {
		g.AddRow(strings.Split(line, ""))
	}
	return g
}

// SideMiddles returns the middle cell of the top, right, bottom and left edge,
// in that order (the same order as Compass). The size is taken from the first
// row, so the grid should be rectangular.
func (g *Grid[T]) SideMiddles() [4]Coord {
	h, w := len(g.Rows), len(g.Rows[0])
	return [4]Coord{{w / 2, 0}, {w - 1, h / 2}, {w / 2, h - 1}, {0, h / 2}}
}

// InBounds reports whether c is a cell of the grid.
func (g *Grid[T]) InBounds(c Coord) bool {
	return c.Y >= 0 && c.Y < len(g.Rows) && c.X >= 0 && c.X < len(g.Rows[c.Y])
}

// FindAll returns the position of every cell equal to v, in reading order.
func (g *Grid[T]) FindAll(v T) (found []Coord) {
	for y, row := range g.Rows {
		for x, cell := range row {
			if cell == v {
				found = append(found, Coord{x, y})
			}
		}
	}
	return found
}

// Distances does one breadth-first search from all starts at once, moving
// up/down/left/right onto cells equal to walkable. It returns the number of
// steps from the nearest start to every cell it reaches. Unlike BFS it never
// grows the grid, and one call covers every target.
func (g *Grid[T]) Distances(walkable T, starts ...Coord) map[Coord]int {
	dist := make(map[Coord]int)
	for _, s := range starts {
		dist[s] = 0
	}
	queue := slices.Clone(starts)
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, d := range Directions4 {
			n := c.Add(d)
			if _, seen := dist[n]; !seen && g.InBounds(n) && g.Rows[n.Y][n.X] == walkable {
				dist[n] = dist[c] + 1
				queue = append(queue, n)
			}
		}
	}
	return dist
}
