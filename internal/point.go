package internal

// Point is a generic 2D coordinate that doubles as a path-finding node.
//
//   - X, Y:   the coordinate.
//   - Parent: the point this one was reached from (follow it back to rebuild a path).
//   - Cost:   the cost/distance accumulated to reach this point.
type Point[T comparable] struct {
	Parent *Point[T]
	X, Y   T
	Cost   int
}
