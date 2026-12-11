// Package internal holds the shared helpers used by every Advent of Code
// solution in this repo: input reading, a generic 2D grid, points and a
// simple queue.
package internal

import "math"

// abs returns the absolute value of a.
// It is unexported, so it is only usable inside this package (e.g. Grid.DrawLine).
func abs(a int) int {
	return int(math.Abs(float64(a)))
}

// SplitStringByN cuts s into consecutive chunks of n characters.
//
//	SplitStringByN("abcdef", 2) => ["ab", "cd", "ef"]
//
// An n <= 0 returns an empty slice and an empty s returns [""].
// Note: len(s) must be a multiple of n, otherwise the last slice goes out of
// range and the function panics.
func SplitStringByN(s string, n int) []string {
	if n <= 0 {
		return []string{} // Handle invalid n
	}
	if s == "" {
		return []string{""} // Handle empty string
	}

	var chunks []string

	for i := 0; i < len(s); i += n {
		end := i + n
		chunks = append(chunks, s[i:end])
	}
	return chunks
}

type Number interface {
	~int | ~int32 | ~int64 | ~float32 | ~float64
}

func Sum[T Number](nums []T) T {
	var total T
	for _, num := range nums {
		total += num
	}
	return total
}

func Product[T Number](nums []T) T {
	total := T(1)
	for _, num := range nums {
		total *= num
	}
	return total
}

func Subtract[T comparable](main, sub []T) []T {
	exclude := make(map[T]struct{}, len(sub))
	for _, item := range sub {
		exclude[item] = struct{}{}
	}

	var result []T
	for _, item := range main {
		if _, found := exclude[item]; !found {
			result = append(result, item)
		}
	}
	return result
}
