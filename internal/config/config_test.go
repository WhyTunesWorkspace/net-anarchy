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
