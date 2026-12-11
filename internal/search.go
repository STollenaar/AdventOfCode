package internal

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
