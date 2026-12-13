package main

import (
	"container/heap"
	"fmt"
	"regexp"

	"github.com/STollenaar/AdventOfCode/internal"
)

var (
	re = regexp.MustCompile(`"(.*?)"`)
)

type Plan struct {
	recursive, mundane internal.Grid[string]
	doorDist           doorTable // door-to-door distances inside the mundane grid
}

// doorTable[a][b] is the number of steps from door a to door b, or -1 if b
// cannot be reached from a.
type doorTable [4][4]int

// Doors sit in the middle of each side of a mundane tile, in the order N, E, S, W.
// Leaving through door d puts you on door (d+2)%4 of the neighbouring tile.
const (
	north = iota
	east
	south
	west
)

var doorDirs = [4]internal.Coord{{X: 0, Y: -1}, {X: 1, Y: 0}, {X: 0, Y: 1}, {X: -1, Y: 0}}

func doorCoords(g internal.Grid[string]) [4]internal.Coord {
	h, w := len(g.Rows), len(g.Rows[0])
	return [4]internal.Coord{{X: w / 2, Y: 0}, {X: w - 1, Y: h / 2}, {X: w / 2, Y: h - 1}, {X: 0, Y: h / 2}}
}

func main() {
	plans := make(map[string]*Plan)

	blocks := internal.SplitBlocks(internal.Reader())
	for i := 0; i < len(blocks); i += 3 {
		room := re.FindAllStringSubmatch(blocks[i][0], -1)[0][1]
		p := &Plan{
			recursive: internal.NewGrid(blocks[i+1]),
			mundane:   internal.NewGrid(blocks[i+2]),
		}
		doors := doorCoords(p.mundane)
		for a := range 4 {
			dist := p.mundane.Distances(".", doors[a])
			for b := range 4 {
				if d, ok := dist[doors[b]]; ok {
					p.doorDist[a][b] = d
				} else {
					p.doorDist[a][b] = -1
				}
			}
		}
		plans[room] = p
	}

	growth := 8
	fmt.Println(shortestPath(plans, "T", growth))
}

func shortestPath(plans map[string]*Plan, startRoom string, growth int) int {
	tables := make(map[string]doorTable)
	for room, p := range plans {
		tables[room] = p.doorDist
	}
	// The starting plan's own recursive grid is one level, plus one per growth.
	for range growth + 1 {
		next := make(map[string]doorTable)
		for room, p := range plans {
			next[room] = combine(p.recursive, tables)
		}
		tables = next
	}
	return tables[startRoom][west][east]
}

func combine(rec internal.Grid[string], tables map[string]doorTable) (out doorTable) {
	edges := doorCoords(rec)
	for from := range 4 {
		dist := doorDistances(rec, tables, node{edges[from], from})
		for to := range 4 {
			if d, ok := dist[node{edges[to], to}]; ok {
				out[from][to] = d
			} else {
				out[from][to] = -1
			}
		}
	}
	return out
}

func doorDistances(rec internal.Grid[string], tables map[string]doorTable, start node) map[node]int {
	dist := map[node]int{start: 0}
	pq := &nodeQueue{{start, 0}}
	push := func(n node, d int) {
		if old, ok := dist[n]; !ok || d < old {
			dist[n] = d
			heap.Push(pq, queued{n, d})
		}
	}

	for pq.Len() > 0 {
		cur := heap.Pop(pq).(queued)
		if cur.dist > dist[cur.node] {
			continue // stale entry
		}

		// Walk to another door of the same cell.
		room := rec.Rows[cur.tile.Y][cur.tile.X]
		for door, d := range tables[room][cur.door] {
			if door != cur.door && d >= 0 {
				push(node{cur.tile, door}, cur.dist+d)
			}
		}

		// Step through this door into the neighbouring cell.
		next := cur.tile.Add(doorDirs[cur.door])
		if rec.InBounds(next) {
			push(node{next, (cur.door + 2) % 4}, cur.dist+1)
		}
	}
	return dist
}

type node struct {
	tile internal.Coord
	door int
}

type queued struct {
	node
	dist int
}

type nodeQueue []queued

func (q nodeQueue) Len() int           { return len(q) }
func (q nodeQueue) Less(i, j int) bool { return q[i].dist < q[j].dist }
func (q nodeQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *nodeQueue) Push(x any)        { *q = append(*q, x.(queued)) }
func (q *nodeQueue) Pop() any {
	old := *q
	it := old[len(old)-1]
	*q = old[:len(old)-1]
	return it
}
