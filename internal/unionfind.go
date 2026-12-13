package internal

// UnionFind tracks which of the items 0..n-1 are joined into the same group.
// It can undo unions back to a Mark, which makes it useful in backtracking
// searches. Find does no path compression, so undoing stays exact; union by
// size keeps Find fast anyway.
type UnionFind struct {
	parent, size []int
	history      []int // roots that were attached to another root, in order
}

// NewUnionFind returns n items, each in a group of its own.
func NewUnionFind(n int) *UnionFind {
	u := &UnionFind{parent: make([]int, n), size: make([]int, n)}
	for i := range n {
		u.parent[i], u.size[i] = i, 1
	}
	return u
}

// Find returns the representative of a's group.
func (u *UnionFind) Find(a int) int {
	for u.parent[a] != a {
		a = u.parent[a]
	}
	return a
}

// Union joins the groups of a and b. It returns false if they were already
// in the same group.
func (u *UnionFind) Union(a, b int) bool {
	a, b = u.Find(a), u.Find(b)
	if a == b {
		return false
	}
	if u.size[a] < u.size[b] {
		a, b = b, a
	}
	u.parent[b] = a
	u.size[a] += u.size[b]
	u.history = append(u.history, b)
	return true
}

// Size returns the number of items in a's group.
func (u *UnionFind) Size(a int) int {
	return u.size[u.Find(a)]
}

// Mark returns a point to Rollback to later.
func (u *UnionFind) Mark() int { return len(u.history) }

// Rollback undoes every Union made since mark was taken.
func (u *UnionFind) Rollback(mark int) {
	for len(u.history) > mark {
		b := u.history[len(u.history)-1]
		u.history = u.history[:len(u.history)-1]
		u.size[u.parent[b]] -= u.size[b]
		u.parent[b] = b
	}
}
