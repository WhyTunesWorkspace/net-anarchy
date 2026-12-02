package probe

import (
	"context"
	"net/http"
	"time"

	"github.com/WhyTunesWorkspace/net-anarchy/internal/config"
)

type Result struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	OK        bool   `json:"ok"`
	Status    int    `json:"status,omitempty"`
	LatencyMS int64  `json:"latency_ms"`
	Error     string `json:"error,omitempty"`
	Critical  bool   `json:"critical"`
}

type Prober struct {
	client *http.Client
}

func New(cfg *config.Config) *Prober {
	timeout := time.Duration(cfg.StrategyTimeout) * time.Second
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	return &Prober{
		client: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 5 {
					return http.ErrUseLastResponse
				}
				return nil
			},
		},
	}
}

func (p *Prober) ProbeAll(ctx context.Context) []Result {
	// ProbeAll in engine passes cfg targets through engine; keep signature simple here.
	// This overload is not used; see ProbeTargets.
	return nil
}

func (p *Prober) ProbeTargets(ctx context.Context, targets []config.Target) []Result {
	results := make([]Result, 0, len(targets))
	for _, t := range targets {
		if !t.Enabled {
			continue
		}
		results = append(results, p.ProbeTarget(ctx, t))
	}
	return results
}

func (p *Prober) ProbeTarget(ctx context.Context, t config.Target) Result {
	start := time.Now()
	r := Result{Name: t.Name, URL: t.URL, Critical: t.Critical}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.URL, nil)
	if err != nil {
		r.Error = err.Error()
		r.LatencyMS = time.Since(start).Milliseconds()
		return r
	}
	req.Header.Set("User-Agent", "NetAnarchyProbe/1.0")

	resp, err := p.client.Do(req)
	r.LatencyMS = time.Since(start).Milliseconds()
	if err != nil {
		r.Error = err.Error()
		return r
	}
	defer resp.Body.Close()
	r.Status = resp.StatusCode
	r.OK = resp.StatusCode > 0 && resp.StatusCode < 500
	return r
}

func AllCriticalOK(targets []config.Target, results []Result) bool {
	criticalNames := map[string]bool{}
	for _, t := range targets {
		if t.Enabled && t.Critical {
			criticalNames[t.Name] = true
		}
	}
	if len(criticalNames) == 0 {
		for _, r := range results {
			if !r.OK {
				return false
			}
		}
		return len(results) > 0
	}
	for _, r := range results {
		if criticalNames[r.Name] && !r.OK {
			return false
		}
	}
	// Ensure every critical target was actually tested
	seen := map[string]bool{}
	for _, r := range results {
		if r.OK {
			seen[r.Name] = true
		}
	}
	for name := range criticalNames {
		if !seen[name] {
			return false
		}
	}
	return true
}
