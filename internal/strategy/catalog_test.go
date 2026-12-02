package strategy

import (
	"strings"
	"testing"
)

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

func TestFilterByService(t *testing.T) {
	all := Filter(DefaultCatalog(), "cloudflare")
	for _, s := range all {
		if len(s.For) > 0 {
			t.Fatalf("cloudflare must not receive service-scoped strategy %s", s.ID)
		}
	}

	discord := Filter(DefaultCatalog(), "discord")
	foundVoice := false
	for _, s := range discord {
		if s.ID == "discord_voice" {
			foundVoice = true
		}
		if s.ID == "youtube_quic" {
			t.Fatal("youtube strategy leaked into discord")
		}
	}
	if !foundVoice {
		t.Fatal("discord_voice strategy missing for discord")
	}
}

func TestHostlistPlaceholder(t *testing.T) {
	for _, s := range DefaultCatalog() {
		joined := strings.Join(s.Args, " ")
		if !strings.Contains(joined, "{HOSTLIST}") {
			t.Fatalf("strategy %s has no {HOSTLIST} placeholder", s.ID)
		}
	}
}
