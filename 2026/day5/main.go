package main

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/STollenaar/AdventOfCode/internal"
)

func main() {
	ops := strings.Fields(strings.NewReplacer("[", "", "]", "").Replace(internal.Reader()[0]))

	fmt.Printf("Part 1: %d\n", internal.Sum(reachable(ops, 3, math.MaxInt)))
	fmt.Printf("Part 2: %d\n", internal.Sum(reachable(ops, math.MaxInt, 9999)))
}

func reachable(ops []string, steps, limit int) []int {
	seen := map[int]bool{0: true}
	frontier := []int{0}
	for i := 0; i < steps && len(frontier) > 0; i++ {
		var next []int
		for _, acc := range frontier {
			for _, op := range ops {
				if v, ok := apply(acc, op); ok && v <= limit && !seen[v] {
					seen[v] = true
					next = append(next, v)
				}
			}
		}
		frontier = next
	}
	return slices.Collect(maps.Keys(seen))
}

func apply(acc int, op string) (int, bool) {
	s := strconv.Itoa(acc)
	switch {
	case op == "bksp":
		return acc / 10, true
	case op == "oct":
		s = strconv.FormatInt(int64(acc), 8)
	case strings.Contains(op, "->"):
		from, to, _ := strings.Cut(op, "->")
		s = strings.ReplaceAll(s, from, to)
	case strings.ContainsAny(op[:1], "*/"):
		n, _ := strconv.Atoi(op[1:])
		switch op[0] {
		case '*':
			return acc * n, true
		case '/':
			return acc / n, n != 0
		}
	default:
		s += op
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
}
