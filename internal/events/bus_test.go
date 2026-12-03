package events

import "testing"

func TestHistoryIsBounded(t *testing.T) {
	bus := NewBus()
	for i := 0; i < 750; i++ {
		bus.Publish(DeviceEvent{ID: string(rune(i))})
	}
	history := bus.History(1000)
	if len(history) != 500 {
		t.Fatalf("history=%d", len(history))
	}
}
