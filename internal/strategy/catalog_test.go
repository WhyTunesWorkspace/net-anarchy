package strategy

import "testing"

func TestDefaultCatalog(t *testing.T) {
	c := DefaultCatalog()
	if len(c) == 0 {
		t.Fatal("catalog must not be empty")
	}
	seen := map[string]bool{}
	for _, s := range c {
		if s.ID == "" || s.Name == "" {
			t.Fatalf("strategy must have id and name: %+v", s)
		}
		if seen[s.ID] {
			t.Fatalf("duplicate strategy id: %s", s.ID)
		}
		seen[s.ID] = true
		if len(s.Args) == 0 {
			t.Fatalf("strategy %s has no args", s.ID)
		}
	}
}
