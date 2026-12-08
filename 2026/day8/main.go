package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/STollenaar/AdventOfCode/internal"
)

func main() {
	lines := internal.Reader()

	seed := strings.Split(lines[0], " ")[1]
	start, _ := strconv.Atoi(strings.Split(lines[1], " ")[2])
	length, _ := strconv.Atoi(strings.Split(lines[2], " ")[2])

	fmt.Printf("Part 1: %s\n", genPW(seed, start, length))
	fmt.Printf("Part 2: %s\n", genPW(seed, start+100000000000000, length))
}

func genPW(seed string, start, length int) string {
	out := make([]byte, length)
	for i := range out {
		out[i] = charAt(seed, start-1+i)
	}
	return string(out)
}

func charAt(seed string, p int) byte {
	for p >= len(seed) {
		off := p - len(seed)
		s := int((math.Sqrt(8*float64(off)+1) + 1) / 2)
		for s*(s-1)/2 > off {
			s--
		}
		for s*(s+1)/2 <= off {
			s++
		}
		i := off - s*(s-1)/2
		p = 2*s - 2 - i
	}
	return seed[p]
}
