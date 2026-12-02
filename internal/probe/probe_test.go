package probe

import (
	"testing"

	"github.com/WhyTunesWorkspace/net-anarchy/internal/config"
)

func TestAllCriticalOK(t *testing.T) {
	targets := []config.Target{
		{Name: "critical", URL: "https://example.com", Enabled: true, Critical: true},
		{Name: "optional", URL: "https://example.org", Enabled: true, Critical: false},
	}

	if !AllCriticalOK(targets, []Result{
		{Name: "critical", OK: true},
		{Name: "optional", OK: false},
	}) {
		t.Fatal("optional failure must not fail critical check")
	}

	if AllCriticalOK(targets, []Result{
		{Name: "critical", OK: false},
		{Name: "optional", OK: true},
	}) {
		t.Fatal("critical failure must fail critical check")
	}

	if AllCriticalOK(targets, []Result{
		{Name: "optional", OK: true},
	}) {
		t.Fatal("missing critical result must fail critical check")
	}
}

func TestAllCriticalOKNoCriticalTargets(t *testing.T) {
	targets := []config.Target{
		{Name: "a", URL: "https://example.com", Enabled: true},
		{Name: "b", URL: "https://example.org", Enabled: true},
	}
	if !AllCriticalOK(targets, []Result{{Name: "a", OK: true}, {Name: "b", OK: true}}) {
		t.Fatal("all reachable targets should pass")
	}
	if AllCriticalOK(targets, []Result{{Name: "a", OK: true}, {Name: "b", OK: false}}) {
		t.Fatal("unreachable target should fail")
	}
}
