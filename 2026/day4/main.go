package main

import (
	"fmt"
	"strings"

	"github.com/STollenaar/AdventOfCode/internal"
)

func main() {
	lines := internal.Reader()

	total := 0
	for _, line := range lines {
		total += shortestPattern(line)
	}
	fmt.Printf("Part 1: %d\n", total)
	fmt.Printf("Part 2: %d\n", shortestPattern(strings.Join(lines, "")))
}

func shortestPattern(line string) int {
	for p := 1; p < len(line); p++ {
		if hasPeriod(line, p) {
			return p
		}
	}
	return len(line)
}

func hasPeriod(line string, p int) bool {
	for r := range p {
		var want byte
		for i := r; i < len(line); i += p {
			c := line[i]
			if c == '?' {
				continue
			}
			if want == 0 {
				want = c
			} else if c != want {
				return false
			}
		}
	}
	return true
}
