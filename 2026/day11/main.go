package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/STollenaar/AdventOfCode/internal"
)

type Op struct {
	sign, off int64
	cond      byte
	thresh    int64
}

func (op Op) applies(acc int64) bool {
	switch op.cond {
	case '<':
		return acc < op.thresh
	case '>':
		return acc > op.thresh
	}
	return true
}

func parse(lines []string) []Op {
	ops := make([]Op, 0, len(lines))
	for _, line := range lines {
		f := strings.Fields(line)
		if len(f) < 5 {
			continue
		}
		var op Op
		if f[2] == "acc" { // acc = acc + c
			op.sign = 1
			op.off, _ = strconv.ParseInt(f[4], 10, 64)
			if f[3] == "-" {
				op.off = -op.off
			}
		} else { // acc = c + acc  |  acc = c - acc
			op.off, _ = strconv.ParseInt(f[2], 10, 64)
			op.sign = 1
			if f[3] == "-" {
				op.sign = -1
			}
		}
		if len(f) >= 9 { // ... if acc < v  |  ... if acc > v
			op.cond = f[7][0]
			op.thresh, _ = strconv.ParseInt(f[8], 10, 64)
		}
		ops = append(ops, op)
	}
	return ops
}

func run(ops []Op, acc int64) int64 {
	for _, op := range ops {
		if op.applies(acc) {
			acc = op.sign*acc + op.off
		}
	}
	return acc
}

// Interval is an inclusive range of acc values.
type Interval struct{ lo, hi int64 }

func (iv Interval) size() int64 { return iv.hi - iv.lo + 1 }

// passRange is the range of acc values for which op runs.
func (op Op) passRange() Interval {
	switch op.cond {
	case '<':
		return Interval{math.MinInt64, op.thresh - 1}
	case '>':
		return Interval{op.thresh + 1, math.MaxInt64}
	}
	return Interval{math.MinInt64, math.MaxInt64}
}

// failRange is the range of acc values for which a conditional op is skipped.
func (op Op) failRange() (Interval, bool) {
	switch op.cond {
	case '<':
		return Interval{op.thresh, math.MaxInt64}, true
	case '>':
		return Interval{math.MinInt64, op.thresh}, true
	}
	return Interval{}, false
}

func intersect(a, b Interval) (Interval, bool) {
	r := Interval{max(a.lo, b.lo), min(a.hi, b.hi)}
	return r, r.lo <= r.hi
}

// inverse maps a range of output values back to the inputs that produce them.
func (op Op) inverse(iv Interval) Interval {
	if op.sign == 1 {
		return Interval{iv.lo - op.off, iv.hi - op.off}
	}
	return Interval{op.off - iv.hi, op.off - iv.lo}
}

// merge sorts intervals and joins ones that overlap or touch.
func merge(ivs []Interval) []Interval {
	sort.Slice(ivs, func(i, j int) bool { return ivs[i].lo < ivs[j].lo })
	out := ivs[:0]
	for _, iv := range ivs {
		if n := len(out); n > 0 && iv.lo <= out[n-1].hi+1 {
			out[n-1].hi = max(out[n-1].hi, iv.hi)
			continue
		}
		out = append(out, iv)
	}
	return out
}

func inputs(ops []Op, targets ...Interval) []Interval {
	cur := merge(targets)
	for i := len(ops) - 1; i >= 0 && len(cur) > 0; i-- {
		op := ops[i]
		pass := op.passRange()
		fail, conditional := op.failRange()
		next := make([]Interval, 0, len(cur)*2)
		for _, iv := range cur {
			if conditional {
				if r, ok := intersect(iv, fail); ok {
					next = append(next, r)
				}
			}
			if r, ok := intersect(op.inverse(iv), pass); ok {
				next = append(next, r)
			}
		}
		cur = merge(next)
	}
	return cur
}

func count(ivs []Interval) (n int64) {
	for _, iv := range ivs {
		n += iv.size()
	}
	return n
}

func main() {
	ops := parse(internal.Reader())

	part1 := run(ops, 2026)
	fmt.Printf("Part 1: %d\n", part1)

	xs := inputs(ops, Interval{2026, 2026})
	fmt.Printf("Part 2: %d\n", count(xs))
}
