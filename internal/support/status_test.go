package support

import "testing"

func TestMatrixHasUniqueIDs(t *testing.T) {
	seen := map[string]bool{}
	for _, item := range Matrix() {
		if item.ID == "" || seen[item.ID] {
			t.Fatalf("invalid or duplicate id %q", item.ID)
		}
		seen[item.ID] = true
	}
}
