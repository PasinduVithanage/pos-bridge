package queue

import "testing"

func TestBoundedDropOldest(t *testing.T) {
	q := New[int](2, DropOldest)
	q.Push(1)
	q.Push(2)
	q.Push(3)
	if q.Len() != 2 || q.Dropped() != 1 {
		t.Fatalf("len=%d dropped=%d", q.Len(), q.Dropped())
	}
	if v := <-q.C(); v != 2 {
		t.Fatalf("oldest remaining=%d", v)
	}
}
func TestBoundedDropNewest(t *testing.T) {
	q := New[int](1, DropNewest)
	if !q.Push(1) || q.Push(2) {
		t.Fatal("unexpected push result")
	}
	if v := <-q.C(); v != 1 {
		t.Fatalf("remaining=%d", v)
	}
}
