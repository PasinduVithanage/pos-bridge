package events

import (
	"github.com/terracode/pos-device-bridge/internal/queue"
	"sync"
)

type Subscription struct {
	ID    uint64
	Queue *queue.Bounded[DeviceEvent]
}
type Bus struct {
	mu         sync.RWMutex
	next       uint64
	subs       map[uint64]*queue.Bounded[DeviceEvent]
	history    []DeviceEvent
	historyCap int
}

func NewBus() *Bus {
	return &Bus{subs: make(map[uint64]*queue.Bounded[DeviceEvent]), historyCap: 500}
}
func (b *Bus) Subscribe(capacity int) Subscription {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.next++
	q := queue.New[DeviceEvent](capacity, queue.DropOldest)
	b.subs[b.next] = q
	return Subscription{b.next, q}
}
func (b *Bus) Unsubscribe(id uint64) { b.mu.Lock(); delete(b.subs, id); b.mu.Unlock() }
func (b *Bus) Publish(e DeviceEvent) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.history) == b.historyCap {
		copy(b.history, b.history[1:])
		b.history[len(b.history)-1] = e
	} else {
		b.history = append(b.history, e)
	}
	for _, q := range b.subs {
		q.Push(e)
	}
}
func (b *Bus) Subscribers() int { b.mu.RLock(); defer b.mu.RUnlock(); return len(b.subs) }
func (b *Bus) History(limit int) []DeviceEvent {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if limit <= 0 || limit > len(b.history) {
		limit = len(b.history)
	}
	start := len(b.history) - limit
	out := make([]DeviceEvent, limit)
	copy(out, b.history[start:])
	return out
}
