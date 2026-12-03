package internal

import "sort"

// Queue is a slice-backed list that can be used as a queue (FIFO), a stack
// (LIFO) or a priority queue (call Sort with a SortFunction).
//
//   - Elements:      the items, index 0 is the "front".
//   - SortFunction:  less-function used by Sort (indexes into Elements).
//   - EqualFunction: custom equality used by PushUnique, Find and FindIndex.
type Queue[T comparable] struct {
	Elements      []T
	SortFunction  func(i, j int) bool
	EqualFunction func(a, b T) bool
}

// Push adds one or more elements to the end (back) of the queue.
func (q *Queue[T]) Push(p ...T) {
	q.Elements = append(q.Elements, p...)
}

// PushUnique is meant to add elements to the end of the queue only if they
// are not already in it (compared with EqualFunction).
// Note: as written it does not do that reliably: it appends all of p once for
// every existing element that differs, and adds nothing to an empty queue.
func (q *Queue[T]) PushUnique(p ...T) {
	for _, t := range p {
		for _, e := range q.Elements {
			if !q.EqualFunction(e, t) {
				q.Elements = append(q.Elements, p...)
			}
		}
	}
}

// Enqueue adds an element to the beginning (front) of the queue.
func (q *Queue[T]) Enqueue(p T) {
	q.Elements = append([]T{p}, q.Elements...)
}

// Delete removes the first element that is == point (uses Go equality, not
// EqualFunction). Does nothing if it is not found.
func (q *Queue[T]) Delete(point T) {
	for i, iQ := range q.Elements {
		if iQ == point {
			q.Elements = append(q.Elements[:i], q.Elements[i+1:]...)
			break
		}
	}
}

// Find returns the first element that matches p according to EqualFunction,
// or nil if none matches. Cast the result back to T: q.Find(x).(T).
func (q *Queue[T]) Find(p T) interface{} {
	for _, iQ := range q.Elements {
		if q.EqualFunction(iQ, p) {
			return iQ
		}
	}
	return nil
}

// FindIndex returns the index of the first element that matches p according
// to EqualFunction, or -1 if none matches.
func (q *Queue[T]) FindIndex(p T) int {
	for i, iQ := range q.Elements {
		if q.EqualFunction(iQ, p) {
			return i
		}
	}
	return -1
}

// Shift removes and returns the element at the start of the queue (FIFO).
// Panics if the queue is empty.
func (q *Queue[T]) Shift() T {
	e := q.Elements[0]
	q.Elements = q.Elements[1:]
	return e
}

// Pop removes and returns the element at the end of the queue (LIFO / stack).
// Panics if the queue is empty.
func (q *Queue[T]) Pop() T {
	e := q.Elements[len(q.Elements)-1]
	q.Elements = q.Elements[:len(q.Elements)-1]
	return e
}

// Sort orders the elements using SortFunction (which must be set first).
// Combine with Shift to get a simple priority queue.
func (q *Queue[T]) Sort() {
	sort.Slice(q.Elements, q.SortFunction)
}

// Empty removes all elements from the queue.
func (q *Queue[T]) Empty() {
	q.Elements = []T{}
}
