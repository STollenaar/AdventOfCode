package main

import (
	"fmt"
	"maps"
	"math/bits"
	"slices"

	"github.com/STollenaar/AdventOfCode/internal"
)

// Each piece connects to a set of sides, as a bitmask indexed like
// internal.Compass: bit 0 north, bit 1 east, bit 2 south, bit 3 west.
const (
	north = 1 << iota
	east
	south
	west
)

var pieces = []struct {
	symbol string
	sides  int
	weight int // score multiplier, see score
}{
	{"|", north | south, 2},
	{"-", east | west, 3},
	{"F", east | south, 5},
	{"J", north | west, 13},
	{"L", north | east, 11},
	{"7", south | west, 7},
}

// score is what piece i is worth at cell c.
func score(i int, c internal.Coord) int {
	return pieces[i].weight * (1 + c.Y + 1000*c.X)
}

type options uint8

const allPieces options = 1<<6 - 1

func (o options) single() bool { return bits.OnesCount8(uint8(o)) == 1 }

// opens reports whether some option has no connection on side (closed) and
// whether some option has one (open).
func (o options) opens(side int) (closed, open bool) {
	for i, p := range pieces {
		if o&(1<<i) == 0 {
			continue
		}
		if p.sides&side != 0 {
			open = true
		} else {
			closed = true
		}
	}
	return closed, open
}

func main() {
	grid := internal.NewGrid(internal.Reader())

	domains, ok := solve(&grid)
	if !ok {
		fmt.Println("no way to fill the grid")
		return
	}

	part1 := 0
	for c, o := range domains {
		if o.single() {
			part1 += score(bits.TrailingZeros8(uint8(o)), c)
		}
	}
	fmt.Printf("Part 1: %d\n", part1)

	// Part 2: fill every open patch so that all pipes form one single loop.
	extra, ok := singleLoop(domains, openPatches(domains))
	if !ok {
		fmt.Println("no single loop possible")
		return
	}
	fmt.Printf("Part 2: %d\n", part1+extra)
}

func openPatches(domains map[internal.Coord]options) (patches [][]internal.Coord) {
	seen := make(map[internal.Coord]bool)
	open := func(c internal.Coord) bool {
		o, isPipe := domains[c]
		return isPipe && !o.single() && !seen[c]
	}
	for c := range domains {
		if !open(c) {
			continue
		}
		seen[c] = true
		patch := []internal.Coord{c}
		for i := 0; i < len(patch); i++ {
			for _, step := range internal.Compass {
				if n := patch[i].Add(step); open(n) {
					seen[n] = true
					patch = append(patch, n)
				}
			}
		}
		slices.SortFunc(patch, internal.Coord.Compare)
		patches = append(patches, patch)
	}
	return patches
}

// port is a side of a patch cell that connects to a known pipe outside the
// patch. Every filling of the patch has the same ports.
type port struct {
	cell internal.Coord
	side int // index into internal.Compass
}

// linking is one way a patch can join its ports up in pairs, with the score of
// the filling that does it and how many fillings do it.
type linking struct {
	pairs    [][2]port
	score    int
	fillings int
}

// singleLoop picks one linking per patch so that, together with the known
// pipes, everything forms one single loop. It returns the score of the
// patches' fillings.
//
// Every port has exactly two connections: the known pipes outside lead it to
// another port, and the patch's linking pairs it with a port inside. So the
// result is always a set of closed loops; it is a single one only if no loop
// closes before the very last pair is added. Patches are tried in reading
// order, which closes small loops early and keeps the search short.
func singleLoop(domains map[internal.Coord]options, patches [][]internal.Coord) (int, bool) {
	slices.SortFunc(patches, func(a, b []internal.Coord) int { return a[0].Compare(b[0]) })
	inPatch := make(map[internal.Coord]bool)
	for _, patch := range patches {
		for _, c := range patch {
			inPatch[c] = true
		}
	}

	ids := make(map[port]int)
	choices := make([][]linking, len(patches))
	for i, patch := range patches {
		for _, p := range patchPorts(domains, patch) {
			ids[p] = len(ids)
		}
		choices[i] = patchLinkings(domains, patch)
	}

	loops := internal.NewUnionFind(len(ids))
	known := func(c internal.Coord) bool { return !inPatch[c] }
	for p, id := range ids {
		// Follow the known pipes from this port to the port at the other end.
		last := walk(p.cell.Add(internal.Compass[p.side]), (p.side+2)%4, known, domains, nil)
		other := ids[port{last.cell.Add(internal.Compass[last.side]), (last.side + 2) % 4}]
		if id < other {
			loops.Union(id, other)
		}
	}

	pairsLeft := len(ids) / 2
	var pick func(i int) (int, bool)
	pick = func(i int) (int, bool) {
		if i == len(patches) {
			return 0, true
		}
		for _, l := range choices[i] {
			undo := loops.Mark()
			closesEarly := false
			for n, pair := range l.pairs {
				a, b := ids[pair[0]], ids[pair[1]]
				if loops.Find(a) == loops.Find(b) && pairsLeft-n > 1 {
					closesEarly = true
					break
				}
				loops.Union(a, b)
			}
			if !closesEarly {
				pairsLeft -= len(l.pairs)
				rest, ok := pick(i + 1)
				pairsLeft += len(l.pairs)
				if ok {
					if l.fillings > 1 {
						fmt.Println("warning: a patch has", l.fillings, "fillings that fit the loop")
					}
					return l.score + rest, true
				}
			}
			loops.Rollback(undo)
		}
		return 0, false
	}
	return pick(0)
}

// patchPorts lists the ports of patch in reading order.
func patchPorts(domains map[internal.Coord]options, patch []internal.Coord) (ports []port) {
	for _, c := range patch {
		for d, step := range internal.Compass {
			if o := domains[c.Add(step)]; o.single() && pieces[bits.TrailingZeros8(uint8(o))].sides&(1<<((d+2)%4)) != 0 {
				ports = append(ports, port{c, d})
			}
		}
	}
	return ports
}

// patchLinkings fills patch in every valid way, drops the fillings that make
// a closed loop of their own inside the patch, and groups the rest by which
// ports they join up.
func patchLinkings(domains map[internal.Coord]options, patch []internal.Coord) []linking {
	ports := patchPorts(domains, patch)
	inside := func(c internal.Coord) bool { return slices.Contains(patch, c) }
	byPairs := make(map[string]*linking)
	var order []string

	fillings(domains, patch, func(chosen map[internal.Coord]int, total int) {
		var pairs [][2]port
		onPath := make(map[internal.Coord]bool)
		ended := make(map[port]bool)
		for _, p := range ports {
			if ended[p] {
				continue
			}
			end := walk(p.cell, p.side, inside, domains, chosen, onPath)
			ended[end] = true
			pairs = append(pairs, [2]port{p, end})
		}
		if len(onPath) < len(patch) {
			return // some cells form a loop of their own
		}
		key := fmt.Sprint(pairs)
		if byPairs[key] == nil {
			byPairs[key] = &linking{pairs: pairs, score: total}
			order = append(order, key)
		}
		byPairs[key].fillings++
	})

	out := make([]linking, len(order))
	for i, key := range order {
		out[i] = *byPairs[key]
	}
	return out
}

func walk(cell internal.Coord, from int, stay func(internal.Coord) bool, domains map[internal.Coord]options, chosen map[internal.Coord]int, onPath ...map[internal.Coord]bool) port {
	for {
		piece, ok := chosen[cell]
		if !ok {
			piece = bits.TrailingZeros8(uint8(domains[cell]))
		}
		for _, m := range onPath {
			m[cell] = true
		}
		out := bits.TrailingZeros(uint(pieces[piece].sides &^ (1 << from)))
		next := cell.Add(internal.Compass[out])
		if !stay(next) {
			return port{cell, out}
		}
		cell, from = next, (out+2)%4
	}
}

func fillings(domains map[internal.Coord]options, patch []internal.Coord, visit func(chosen map[internal.Coord]int, total int)) {
	chosen := make(map[internal.Coord]int, len(patch))

	// sidesAt returns the sides of the piece at c, and false if it is not
	// decided yet.
	sidesAt := func(c internal.Coord) (int, bool) {
		if i, ok := chosen[c]; ok {
			return pieces[i].sides, true
		}
		o, isPipe := domains[c]
		switch {
		case !isPipe:
			return 0, true // wall or edge: no connections
		case o.single():
			return pieces[bits.TrailingZeros8(uint8(o))].sides, true
		}
		return 0, false
	}

	var fill func(at, total int)
	fill = func(at, total int) {
		if at == len(patch) {
			visit(chosen, total)
			return
		}
		c := patch[at]
		for i, p := range pieces {
			if domains[c]&(1<<i) == 0 {
				continue
			}
			fits := true
			for d, step := range internal.Compass {
				if n, decided := sidesAt(c.Add(step)); decided {
					opposite := 1 << ((d + 2) % 4)
					fits = fits && (p.sides&(1<<d) != 0) == (n&opposite != 0)
				}
			}
			if fits {
				chosen[c] = i
				fill(at+1, total+score(i, c))
				delete(chosen, c)
			}
		}
	}
	fill(0, 0)
}

func solve(grid *internal.Grid[string]) (map[internal.Coord]options, bool) {
	domains := make(map[internal.Coord]options)
	for y, row := range grid.Rows {
		for x, cell := range row {
			c := internal.Coord{X: x, Y: y}
			switch cell {
			case "#":
			case ".":
				domains[c] = allPieces
			default:
				for i, p := range pieces {
					if p.symbol == cell {
						domains[c] = 1 << i
					}
				}
			}
		}
	}
	if !propagate(domains, slices.Collect(maps.Keys(domains))) {
		return nil, false
	}

	for changed := true; changed; {
		changed = false
		for c, o := range domains {
			if o.single() {
				continue
			}
			for i := range pieces {
				if o&(1<<i) == 0 {
					continue
				}
				trial := maps.Clone(domains)
				trial[c] = 1 << i
				if !propagate(trial, []internal.Coord{c}) {
					domains[c] &^= 1 << i
					if !propagate(domains, []internal.Coord{c}) {
						return nil, false
					}
					changed = true
				}
			}
		}
	}
	return domains, true
}

func propagate(domains map[internal.Coord]options, todo []internal.Coord) bool {
	queued := make(map[internal.Coord]bool)
	for _, c := range todo {
		queued[c] = true
	}

	for len(todo) > 0 {
		c := todo[0]
		todo = todo[1:]
		queued[c] = false

		for d, step := range internal.Compass {
			n := c.Add(step)
			side, opposite := 1<<d, 1<<((d+2)%4)

			// What may c have on this side, given the neighbour?
			canClose, canOpen := true, false
			if nd, isPipe := domains[n]; isPipe {
				canClose, canOpen = nd.opens(opposite)
			}

			kept := domains[c]
			for i, p := range pieces {
				if (p.sides&side != 0 && !canOpen) || (p.sides&side == 0 && !canClose) {
					kept &^= 1 << i
				}
			}
			if kept == domains[c] {
				continue
			}
			if kept == 0 {
				return false
			}
			domains[c] = kept
			// c lost options, so its neighbours may lose some too.
			for _, step := range internal.Compass {
				if m := c.Add(step); !queued[m] {
					if _, isPipe := domains[m]; isPipe {
						queued[m] = true
						todo = append(todo, m)
					}
				}
			}
		}
	}
	return true
}
