package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/STollenaar/AdventOfCode/internal"
)

var (
	waypoints = []string{"r", "o", "y", "g", "b", "v"}
)

func main() {
	max := 6
	program := strings.Split(internal.Reader()[0], "")

	fmt.Printf("Part 1: %d\n", getDistances(program))

	key := func(step string) int { return (max - slices.Index(waypoints, step)) % max }
	slices.SortFunc(program, func(a, b string) int { return key(a) - key(b) })

	fmt.Printf("Part 2: %d\n", getDistances(program))
}

func getDistances(program []string) int {
	position, distance, max := 0, 0, 6

	for _, step := range program {
		index := slices.Index(waypoints, step)

		if index > position {
			distance += (index - position)
			position = index
		} else if index < position {
			distance += ((max - position) + index)
			position = index
		} else {
			distance += max
		}
	}
	return distance
}
