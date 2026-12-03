package queue

import "sync/atomic"

type OverflowPolicy string

const (
	DropNewest OverflowPolicy = "drop_newest"
	DropOldest OverflowPolicy = "drop_oldest"
)

type Bounded[T any] struct {
	ch      chan T
	policy  OverflowPolicy
	dropped atomic.Uint64
}

func New[T any](capacity int, policy OverflowPolicy) *Bounded[T] {
	if capacity < 1 {
		capacity = 1
	}
	return &Bounded[T]{ch: make(chan T, capacity), policy: policy}
}
func (q *Bounded[T]) Push(v T) bool {
	select {
	case q.ch <- v:
		return true
	default:
	}
	if q.policy == DropOldest {
		select {
		case <-q.ch:
		default:
		}
		select {
		case q.ch <- v:
			q.dropped.Add(1)
			return true
		default:
		}
	}
	q.dropped.Add(1)
	return false
}
func (q *Bounded[T]) C() <-chan T     { return q.ch }
func (q *Bounded[T]) Len() int        { return len(q.ch) }
func (q *Bounded[T]) Cap() int        { return cap(q.ch) }
func (q *Bounded[T]) Dropped() uint64 { return q.dropped.Load() }
