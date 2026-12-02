package engine

import (
	"path/filepath"
	"testing"

	"github.com/WhyTunesWorkspace/net-anarchy/internal/config"
)

func TestEngineTargets(t *testing.T) {
	cfg := config.Default()
	cfg.Normalize()
	cfg.WinwsPath = filepath.Join(t.TempDir(), "winws.exe")
	cfg.DataDir = t.TempDir()
	cfg.AutoStart = false

	e := New(cfg)
	if got := len(e.Status().Targets); got != 3 {
		t.Fatalf("targets = %d, want 3", got)
	}

	added := e.AddTarget(config.Target{
		Name:    "Example",
		URL:     "https://example.com/page",
		Enabled: true,
		Mode:    "tunnel",
	})
	if added.ID != "example" {
		t.Fatalf("added id = %q", added.ID)
	}
	if err := e.StartTarget(added.ID, ""); err != nil {
		t.Fatal(err)
	}

	var found bool
	for _, ts := range e.Status().Targets {
		if ts.ID == added.ID {
			found = true
			if ts.Mode != "tunnel" {
				t.Fatalf("mode = %q", ts.Mode)
			}
			if ts.StrategyName != "tunnel" {
				t.Fatalf("strategy name = %q", ts.StrategyName)
			}
			if ts.ProcessRunning {
				t.Fatal("tunnel target must not start winws")
			}
		}
	}
	if !found {
		t.Fatal("added target missing from status")
	}

	if !e.RemoveTarget(added.ID) {
		t.Fatal("remove target failed")
	}
}
