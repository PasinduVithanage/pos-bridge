package device

import "testing"

func TestRegistryVisibility(t *testing.T) {
	r := NewRegistry()
	r.Upsert(Device{ID: "one", Name: "One", ExposeToWebsite: false})
	r.Upsert(Device{ID: "two", Name: "Two", ExposeToWebsite: true})
	if got := len(r.List(true)); got != 1 {
		t.Fatalf("visible=%d", got)
	}
	if err := r.SetVisibility("one", true); err != nil {
		t.Fatal(err)
	}
	if got := len(r.List(true)); got != 2 {
		t.Fatalf("visible after update=%d", got)
	}
}
