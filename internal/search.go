package internal

import "container/heap"

// AStar returns the fewest steps from start to a state where done is true,
// where every step costs 1. next lists the states one step away, key turns a
// state into something comparable for the visited set, and h estimates the
// steps still needed. h must never overestimate, and must drop by at most 1
// per step; h returning 0 everywhere turns this into a plain BFS.
// ok is false if no reachable state is done.
func AStar[S any, K comparable](start S, key func(S) K, next func(S) []S, h func(S) int, done func(S) bool) (steps int, ok bool) {
	type entry struct {
		state S
		steps int
	}
	// buckets[f] holds states whose steps + h is f, so the lowest f is
	// always the next bucket that is not empty.
	buckets := make([][]entry, h(start)+1)
	buckets[h(start)] = []entry{{start, 0}}
	best := map[K]int{key(start): 0}

	for f := 0; f < len(buckets); f++ {
		for len(buckets[f]) > 0 {
			e := buckets[f][len(buckets[f])-1]
			buckets[f] = buckets[f][:len(buckets[f])-1]
			if e.steps > best[key(e.state)] {
				continue // already reached in fewer steps
			}
			if done(e.state) {
				return e.steps, true
			}
			for _, n := range next(e.state) {
				k := key(n)
				if s, seen := best[k]; seen && s <= e.steps+1 {
					continue
				}
				best[k] = e.steps + 1
				nf := e.steps + 1 + h(n)
				for len(buckets) <= nf {
					buckets = append(buckets, nil)
				}
				buckets[nf] = append(buckets[nf], entry{n, e.steps + 1})
			}
		}
	}
	return 0, false
}

// Edge is a step to the state To that costs Cost (which must not be negative).
type Edge[K comparable] struct {
	To   K
	Cost int
}

// Dijkstra returns the cheapest total cost from start to every state it can
// reach, where next lists the steps out of a state and what each one costs.
// Use it instead of AStar or Grid.Distances when steps cost different amounts.
func Dijkstra[K comparable](start K, next func(K) []Edge[K]) map[K]int {
	dist := map[K]int{start: 0}
	pq := &costHeap[K]{{start, 0}}
	for pq.Len() > 0 {
		cur := heap.Pop(pq).(Edge[K])
		if cur.Cost > dist[cur.To] {
			continue // already reached more cheaply
		}
		for _, e := range next(cur.To) {
			d := cur.Cost + e.Cost
			if old, seen := dist[e.To]; !seen || d < old {
				dist[e.To] = d
				heap.Push(pq, Edge[K]{e.To, d})
			}
		}
	}
	return dist
}

// costHeap is a min-heap of states ordered by Cost, for container/heap.
type costHeap[K comparable] []Edge[K]

func (h costHeap[K]) Len() int           { return len(h) }
func (h costHeap[K]) Less(i, j int) bool { return h[i].Cost < h[j].Cost }
func (h costHeap[K]) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *costHeap[K]) Push(x any)        { *h = append(*h, x.(Edge[K])) }
func (h *costHeap[K]) Pop() any {
	old := *h
	e := old[len(old)-1]
	*h = old[:len(old)-1]
	return e
}
