package main

import (
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/STollenaar/AdventOfCode/internal"
)

func main() {
	lines := internal.Reader()

	things := make(map[int]int)

	for _, line := range lines {
		id, _ := strconv.Atoi(line)
		things[id] = things[id] + 1
	}

	keys := slices.Collect(maps.Keys(things))

	slices.SortFunc(keys, func(a, b int) int {
		return things[b] - things[a]
	})

	fmt.Printf("Part A: %d\n", keys[0]*keys[1]*keys[2])
	fmt.Printf("Part B: %d\n", keys[len(keys)-3]*keys[len(keys)-2]*keys[len(keys)-1])
}
