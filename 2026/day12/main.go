package main

import (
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

// tableRow looks up the distance to each door's key in dist, or -1 if the
// door was not reached.
func tableRow[K comparable](dist map[K]int, key func(door int) K) (row [4]int) {
	for door := range 4 {
		if d, ok := dist[key(door)]; ok {
			row[door] = d
		} else {
			row[door] = -1
		}
	}
	return row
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
		doors := p.mundane.SideMiddles()
		for door := range 4 {
			dist := p.mundane.Distances(".", doors[door])
			p.doorDist[door] = tableRow(dist, func(to int) internal.Coord { return doors[to] })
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
	next := func(cur node) (edges []internal.Edge[node]) {
		room := rec.Rows[cur.tile.Y][cur.tile.X]
		for door, d := range tables[room][cur.door] {
			if door != cur.door && d >= 0 {
				edges = append(edges, internal.Edge[node]{To: node{cur.tile, door}, Cost: d})
			}
		}
		if tile := cur.tile.Add(internal.Compass[cur.door]); rec.InBounds(tile) {
			edges = append(edges, internal.Edge[node]{To: node{tile, (cur.door + 2) % 4}, Cost: 1})
		}
		return edges
	}

	edges := rec.SideMiddles()
	for door := range 4 {
		dist := internal.Dijkstra(node{edges[door], door}, next)
		out[door] = tableRow(dist, func(to int) node { return node{edges[to], to} })
	}
	return out
}

type node struct {
	tile internal.Coord
	door int
}
