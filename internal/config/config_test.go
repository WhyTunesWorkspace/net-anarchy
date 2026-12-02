package config

import (
	"path/filepath"
	"testing"
)

func TestNormalizeDefaults(t *testing.T) {
	c := &Config{}
	c.Normalize()

	if c.ListenAddr != "127.0.0.1:16789" {
		t.Fatalf("unexpected listen addr: %q", c.ListenAddr)
	}
	if c.WinwsPath != "bin\\winws.exe" && c.WinwsPath != "bin/winws.exe" {
		t.Fatalf("unexpected winws path: %q", c.WinwsPath)
	}
	if c.CheckInterval().Seconds() != 60 {
		t.Fatalf("unexpected check interval: %v", c.CheckInterval())
	}
	if len(c.Targets) == 0 {
		t.Fatal("expected default targets")
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/config.json"
	c := Default()
	c.ListenAddr = "127.0.0.1:18000"
	if err := c.Save(path); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.ListenAddr != c.ListenAddr {
		t.Fatalf("got %q, want %q", got.ListenAddr, c.ListenAddr)
	}
}

func TestResolveRelativePaths(t *testing.T) {
	base := t.TempDir()
	c := Default()
	c.Normalize()
	c.Resolve(base)
	if !filepath.IsAbs(c.BinDir) || !filepath.IsAbs(c.WinwsPath) || !filepath.IsAbs(c.DataDir) {
		t.Fatalf("paths must be absolute: %+v", c)
	}
	if c.WinwsPath != filepath.Join(base, "bin", "winws.exe") {
		t.Fatalf("unexpected winws path: %q", c.WinwsPath)
	}
}

func TestDomainsFromURL(t *testing.T) {
	got := DomainsFromURL("https://www.example.com/some/page?x=1")
	want := []string{"www.example.com", "example.com"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestAddTargetUniqueIDs(t *testing.T) {
	c := Default()
	c.Normalize()
	a := c.AddTarget(Target{Name: "Reddit", URL: "https://www.reddit.com/", Enabled: true, Mode: "dpi"})
	b := c.AddTarget(Target{Name: "Reddit", URL: "https://redd.it/", Enabled: true, Mode: "dpi"})
	if a.ID == b.ID {
		t.Fatalf("expected unique ids, got %q and %q", a.ID, b.ID)
	}
	if len(b.Domains) == 0 {
		t.Fatal("expected domains to be derived from URL")
	}
}

func TestMigrateV1RemovesUnsupportedServices(t *testing.T) {
	c := &Config{
		Targets: []Target{
			{Name: "Discord", URL: "https://discord.com/api/v10/gateway", Enabled: true},
			{Name: "Spotify", URL: "https://api.spotify.com/", Enabled: true},
			{Name: "Telegram", URL: "https://api.telegram.org", Enabled: true},
		},
		WinwsExtraArgs: []string{"--hostlist=lists/old.txt", "--dpi-desync=fake"},
	}
	c.Normalize()
	if c.SchemaVersion != 2 {
		t.Fatalf("schema version = %d", c.SchemaVersion)
	}
	for _, target := range c.Targets {
		if target.Name == "Spotify" || target.Name == "Telegram" {
			t.Fatalf("unsupported service was not removed: %+v", target)
		}
		if target.Name == "Cloudflare" {
			found := false
			for _, d := range target.Domains {
				if d == "cloudflare.com" {
					found = true
				}
			}
			if !found {
				t.Fatalf("cloudflare profile was not upgraded: %+v", target)
			}
		}
	}
	if len(c.WinwsExtraArgs) != 1 || c.WinwsExtraArgs[0] != "--dpi-desync=fake" {
		t.Fatalf("unexpected extra args: %v", c.WinwsExtraArgs)
	}
}
