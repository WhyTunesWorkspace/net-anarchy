package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Config is the on-disk configuration for Net Anarchy.
type Config struct {
	ListenAddr string `json:"listen_addr"`

	// BinDir contains winws.exe and its support files (WinDivert.dll, lua/, etc.).
	BinDir string `json:"bin_dir"`
	// WinwsPath overrides the winws executable path. Empty means <BinDir>/winws.exe.
	WinwsPath string `json:"winws_path"`
	// WinwsExtraArgs are appended to every strategy invocation (for example --hostlist=...).
	WinwsExtraArgs []string `json:"winws_extra_args"`

	DataDir string `json:"data_dir"`

	AutoStart  bool `json:"auto_start"`
	AutoSwitch bool `json:"auto_switch"`

	CheckIntervalS  int `json:"check_interval_seconds"`
	FailThreshold   int `json:"fail_threshold"`
	StrategyTimeout int `json:"strategy_timeout_seconds"`
	StartDelayS     int `json:"start_delay_seconds"`

	Targets []Target `json:"targets"`
}

// Target is a service endpoint used for health checks.
type Target struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Kind     string `json:"kind"` // http
	Enabled  bool   `json:"enabled"`
	Critical bool   `json:"critical"`
}

func Default() *Config {
	return &Config{
		ListenAddr:      "127.0.0.1:16789",
		BinDir:          "bin",
		DataDir:         "data",
		AutoStart:       true,
		AutoSwitch:      true,
		CheckIntervalS:  60,
		FailThreshold:   3,
		StrategyTimeout: 20,
		StartDelayS:     3,
		Targets: []Target{
			{Name: "YouTube", URL: "https://www.youtube.com/generate_204", Kind: "http", Enabled: true, Critical: true},
			{Name: "Discord", URL: "https://discord.com/api/v10/gateway", Kind: "http", Enabled: true, Critical: true},
			{Name: "Telegram", URL: "https://api.telegram.org", Kind: "http", Enabled: true, Critical: true},
			{Name: "Spotify", URL: "https://api.spotify.com/", Kind: "http", Enabled: true, Critical: false},
			{Name: "SoundCloud", URL: "https://soundcloud.com/", Kind: "http", Enabled: true, Critical: false},
			{Name: "Cloudflare", URL: "https://1.1.1.1/cdn-cgi/trace", Kind: "http", Enabled: true, Critical: false},
		},
	}
}

func (c *Config) Normalize() {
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
	if c.StartDelayS <= 0 {
		c.StartDelayS = 3
	}
	if len(c.Targets) == 0 {
		c.Targets = Default().Targets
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
	c.Normalize()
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
