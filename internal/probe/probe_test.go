package probe

import "testing"

func TestAllOK(t *testing.T) {
	if !AllOK([]Result{{Name: "a", OK: true}, {Name: "b", OK: true}}) {
		t.Fatal("all reachable targets should pass")
	}
	if AllOK([]Result{{Name: "a", OK: true}, {Name: "b", OK: false}}) {
		t.Fatal("unreachable target should fail")
	}
	if AllOK(nil) {
		t.Fatal("empty result must fail")
	}
}
