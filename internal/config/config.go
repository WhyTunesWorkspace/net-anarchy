package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Config is the on-disk configuration for Net Anarchy.
type Config struct {
	SchemaVersion int    `json:"schema_version"`
	ListenAddr    string `json:"listen_addr"`

	// BinDir contains winws.exe and its support files (WinDivert.dll, etc.).
	BinDir string `json:"bin_dir"`
	// WinwsPath overrides the winws executable path. Empty means <BinDir>/winws.exe.
	WinwsPath string `json:"winws_path"`
	// WinwsExtraArgs are appended to every per-service strategy invocation.
	WinwsExtraArgs []string `json:"winws_extra_args"`

	DataDir string `json:"data_dir"`

	AutoStart  bool `json:"auto_start"`
	AutoSwitch bool `json:"auto_switch"`

	CheckIntervalS   int `json:"check_interval_seconds"`
	FailThreshold    int `json:"fail_threshold"`
	StrategyTimeout  int `json:"strategy_timeout_seconds"`
	TestTimeoutMS    int `json:"test_timeout_ms"`
	TestStartDelayMS int `json:"test_start_delay_ms"`
	StartDelayS      int `json:"start_delay_seconds"`

	Targets []Target     `json:"targets"`
	Tunnel  TunnelConfig `json:"tunnel"`

	// DNSOverHTTPS enables DoH resolution for probes, so blocked system DNS
	// does not produce false failures.
	DNSOverHTTPS bool   `json:"dns_over_https"`
	DoHEndpoint  string `json:"doh_endpoint"`
}

// Target is a service profile: one test URL, a set of domains and a strategy.
type Target struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	URL        string   `json:"url"`
	Domains    []string `json:"domains"`
	Enabled    bool     `json:"enabled"`
	Mode       string   `json:"mode"` // dpi or tunnel
	StrategyID string   `json:"strategy_id,omitempty"`
}

type TunnelConfig struct {
	Enabled    bool   `json:"enabled"`
	ListenAddr string `json:"listen_addr"`
	Upstream   string `json:"upstream"`
}

func Default() *Config {
	return &Config{
		SchemaVersion:    3,
		ListenAddr:       "127.0.0.1:16789",
		BinDir:           "bin",
		DataDir:          "data",
		AutoStart:        true,
		AutoSwitch:       true,
		CheckIntervalS:   60,
		FailThreshold:    3,
		StrategyTimeout:  20,
		TestTimeoutMS:    3500,
		TestStartDelayMS: 700,
		StartDelayS:      3,
		Targets:          DefaultTargets(),
		Tunnel: TunnelConfig{
			Enabled:    false,
			ListenAddr: "127.0.0.1:1080",
		},
		DNSOverHTTPS: true,
		DoHEndpoint:  "https://cloudflare-dns.com/dns-query",
	}
}

func DefaultTargets() []Target {
	return []Target{
		{
			ID:      "discord",
			Name:    "Discord",
			URL:     "https://discord.com/api/v10/gateway",
			Enabled: true,
			Mode:    "dpi",
			Domains: []string{
				"discord.com", "discord.gg", "discordapp.com", "discordapp.net",
				"discord.media", "discordstatus.com", "discord.dev", "discord.new",
				"discord.gift", "discord.gifts", "discord.co", "discord.store", "dis.gd",
				"discord-attachments-uploads-prd.storage.googleapis.com",
			},
		},
		{
			ID:      "youtube",
			Name:    "YouTube",
			URL:     "https://www.youtube.com/generate_204",
			Enabled: true,
			Mode:    "dpi",
			Domains: []string{
				"youtube.com", "youtu.be", "googlevideo.com", "ytimg.com", "ggpht.com",
				"youtube-nocookie.com", "youtubei.googleapis.com", "youtube.googleapis.com",
				"googleusercontent.com",
			},
		},
		{
			ID:      "cloudflare",
			Name:    "Cloudflare",
			URL:     "https://www.cloudflare.com/cdn-cgi/trace",
			Enabled: true,
			Mode:    "dpi",
			Domains: []string{
				"cloudflare.com", "cloudflare-dns.com", "cloudflareclient.com",
				"cloudflareinsights.com", "cloudflarestream.com", "cloudflareapps.com",
				"cloudflareaccess.com", "cloudflare-ech.com", "cloudflareok.com",
				"cloudflareportal.com", "cloudflarestatus.com", "cloudflaretest.com",
				"cloudflarebolt.com", "cloudflarepartners.com", "cloudflarepreview.com",
				"cloudflareresolve.com", "cloudflaressl.com", "cloudflarestorage.com",
			},
		},
	}
}

func (c *Config) Normalize() {
	if c.SchemaVersion < 2 {
		c.migrateV1()
	}
	if c.SchemaVersion < 3 {
		c.migrateV2()
	}
	c.SchemaVersion = 3
	if c.ListenAddr == "" {
		c.ListenAddr = "127.0.0.1:16789"
	}
	if c.BinDir == "" {
		c.BinDir = "bin"
	}
	if c.DataDir == "" {
		c.DataDir = "data"
	}
	if c.WinwsPath == "" {
		c.WinwsPath = filepath.Join(c.BinDir, "winws.exe")
	}
	if c.CheckIntervalS <= 0 {
		c.CheckIntervalS = 60
	}
	if c.FailThreshold <= 0 {
		c.FailThreshold = 3
	}
	if c.StrategyTimeout <= 0 {
		c.StrategyTimeout = 20
	}
	if c.TestTimeoutMS <= 0 {
		c.TestTimeoutMS = 3500
	}
	if c.TestStartDelayMS <= 0 {
		c.TestStartDelayMS = 700
	}
	if c.StartDelayS <= 0 {
		c.StartDelayS = 3
	}
	if len(c.Targets) == 0 {
		c.Targets = DefaultTargets()
	}
	if c.Tunnel.ListenAddr == "" {
		c.Tunnel.ListenAddr = "127.0.0.1:1080"
	}
	if c.DoHEndpoint == "" {
		c.DoHEndpoint = "https://cloudflare-dns.com/dns-query"
	}

	used := map[string]int{}
	for i := range c.Targets {
		t := &c.Targets[i]
		if t.Mode == "" {
			t.Mode = "dpi"
		}
		if len(t.Domains) == 0 && t.URL != "" {
			t.Domains = DomainsFromURL(t.URL)
		}
		t.Domains = normalizeDomains(t.Domains)
		if t.Name == "" {
			if len(t.Domains) > 0 {
				t.Name = t.Domains[0]
			} else {
				t.Name = "Service"
			}
		}
		if t.URL == "" && len(t.Domains) > 0 {
			t.URL = "https://" + t.Domains[0] + "/"
		}
		base := t.ID
		if base == "" {
			base = slug(t.Name)
		}
		if base == "" {
			base = "service"
		}
		used[base]++
		if used[base] > 1 {
			t.ID = fmt.Sprintf("%s-%d", base, used[base])
		} else {
			t.ID = base
		}
	}
}

func (c *Config) migrateV1() {
	removed := []string{"spotify.com", "soundcloud.com", "telegram.org"}
	defaults := map[string]Target{}
	for _, t := range DefaultTargets() {
		defaults[strings.ToLower(t.Name)] = t
	}
	var kept []Target
	for _, t := range c.Targets {
		hay := strings.ToLower(t.Name + " " + t.URL)
		drop := false
		for _, r := range removed {
			if strings.Contains(hay, r) {
				drop = true
				break
			}
		}
		if drop {
			continue
		}
		if d, ok := defaults[strings.ToLower(t.Name)]; ok {
			kept = append(kept, d)
			continue
		}
		kept = append(kept, t)
	}
	c.Targets = kept

	// Old global hostlist/ipset flags no longer apply: each service now gets
	// its own generated hostlist.
	var extra []string
	for _, a := range c.WinwsExtraArgs {
		if strings.HasPrefix(a, "--hostlist") || strings.HasPrefix(a, "--ipset") {
			continue
		}
		extra = append(extra, a)
	}
	c.WinwsExtraArgs = extra
}

// migrateV2 refreshes built-in service profiles that were derived from the old
// schema: those had incomplete domain lists (for example Cloudflare = 1.1.1.1
// and YouTube without googlevideo.com). User settings and custom services are
// preserved.
func (c *Config) migrateV2() {
	if !c.DNSOverHTTPS {
		c.DNSOverHTTPS = true
	}
	defaults := map[string]Target{}
	for _, t := range DefaultTargets() {
		defaults[t.ID] = t
	}
	for i := range c.Targets {
		t := &c.Targets[i]
		d, ok := defaults[t.ID]
		if !ok {
			continue
		}
		t.Name = d.Name
		t.URL = d.URL
		t.Domains = append([]string(nil), d.Domains...)
		if t.Mode == "" {
			t.Mode = d.Mode
		}
		if !t.Enabled {
			t.Enabled = true
		}
	}
}

// Resolve makes relative paths absolute against baseDir (usually the directory
// containing config.json). This keeps the installed app working regardless of
// the current working directory.
func (c *Config) Resolve(baseDir string) {
	if !filepath.IsAbs(c.BinDir) {
		c.BinDir = filepath.Join(baseDir, c.BinDir)
	}
	if !filepath.IsAbs(c.DataDir) {
		c.DataDir = filepath.Join(baseDir, c.DataDir)
	}
	if !filepath.IsAbs(c.WinwsPath) {
		if filepath.Dir(c.WinwsPath) == "." {
			c.WinwsPath = filepath.Join(c.BinDir, c.WinwsPath)
		} else {
			c.WinwsPath = filepath.Join(baseDir, c.WinwsPath)
		}
	}
}

func (c *Config) CheckInterval() time.Duration {
	return time.Duration(c.CheckIntervalS) * time.Second
}

func (c *Config) StartDelay() time.Duration {
	return time.Duration(c.StartDelayS) * time.Second
}

func (c *Config) ProbeTimeout() time.Duration {
	return time.Duration(c.StrategyTimeout) * time.Second
}

func (c *Config) TestProbeTimeout() time.Duration {
	return time.Duration(c.TestTimeoutMS) * time.Millisecond
}

func (c *Config) TestStartDelay() time.Duration {
	return time.Duration(c.TestStartDelayMS) * time.Millisecond
}

func (c *Config) TargetByID(id string) (Target, bool) {
	for _, t := range c.Targets {
		if t.ID == id {
			return t, true
		}
	}
	return Target{}, false
}

func (c *Config) AddTarget(t Target) Target {
	t.ID = slug(t.ID)
	if t.ID == "" {
		t.ID = slug(t.Name)
	}
	if t.ID == "" {
		t.ID = "service"
	}
	base := t.ID
	n := 1
	for {
		exists := false
		for _, existing := range c.Targets {
			if existing.ID == t.ID {
				exists = true
				break
			}
		}
		if !exists {
			break
		}
		n++
		t.ID = fmt.Sprintf("%s-%d", base, n)
	}
	c.Targets = append(c.Targets, t)
	c.Normalize()
	for _, existing := range c.Targets {
		if existing.ID == t.ID {
			return existing
		}
	}
	return t
}

func (c *Config) RemoveTarget(id string) bool {
	for i, t := range c.Targets {
		if t.ID == id {
			c.Targets = append(c.Targets[:i], c.Targets[i+1:]...)
			return true
		}
	}
	return false
}

func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			c := Default()
			c.Normalize()
			if err := c.Save(path); err != nil {
				return nil, err
			}
			if abs, absErr := filepath.Abs(path); absErr == nil {
				c.Resolve(filepath.Dir(abs))
			}
			return c, nil
		}
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	needsMigrate := c.SchemaVersion < 3
	c.Normalize()
	if needsMigrate {
		_ = c.Save(path)
	}
	if abs, err := filepath.Abs(path); err == nil {
		c.Resolve(filepath.Dir(abs))
	}
	return &c, nil
}

func (c *Config) Save(path string) error {
	c.Normalize()
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o644)
}

// SaveRelative writes a copy of the config with paths inside the config
// directory converted back to relative form.
func (c *Config) SaveRelative(path string) error {
	cp := *c
	base := filepath.Dir(path)
	cp.BinDir = relativize(base, c.BinDir)
	cp.DataDir = relativize(base, c.DataDir)
	cp.WinwsPath = relativize(base, c.WinwsPath)
	return cp.Save(path)
}

func relativize(base, p string) string {
	if p == "" || !filepath.IsAbs(p) {
		return p
	}
	rel, err := filepath.Rel(base, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return p
	}
	return rel
}

func DomainsFromURL(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil
	}
	host := strings.ToLower(u.Hostname())
	if host == "" {
		return nil
	}
	out := []string{host}
	if strings.HasPrefix(host, "www.") {
		out = append(out, strings.TrimPrefix(host, "www."))
	}
	return normalizeDomains(out)
}

func NormalizeDomain(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return ""
	}
	if strings.Contains(s, "://") {
		if u, err := url.Parse(s); err == nil {
			s = u.Hostname()
		}
	} else if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimPrefix(s, "*.")
	s = strings.TrimPrefix(s, ".")
	s = strings.TrimSuffix(s, ".")
	return s
}

func normalizeDomains(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, raw := range in {
		for _, part := range strings.FieldsFunc(raw, func(r rune) bool {
			return r == ',' || r == ';' || r == '\n' || r == '\r' || r == ' ' || r == '\t'
		}) {
			d := NormalizeDomain(part)
			if d == "" || seen[d] {
				continue
			}
			seen[d] = true
			out = append(out, d)
		}
	}
	return out
}

func slug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
