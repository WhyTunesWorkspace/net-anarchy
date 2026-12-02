package probe

import (
	"context"
	"net"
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
}

type Prober struct {
	client *http.Client
}

type DialFunc func(ctx context.Context, network, addr string) (net.Conn, error)

func New(cfg *config.Config) *Prober {
	return NewWithDialerTimeout(cfg, nil, 0)
}

func NewWithDoH(cfg *config.Config, timeout time.Duration) *Prober {
	p := NewWithDialerTimeout(cfg, nil, timeout)
	if cfg.DNSOverHTTPS {
		resolver := NewResolver(cfg.DoHEndpoint)
		if transport, ok := p.client.Transport.(*http.Transport); ok {
			transport.DialContext = resolver.DialContext
		}
	}
	return p
}

func NewWithDialer(cfg *config.Config, dial DialFunc) *Prober {
	return NewWithDialerTimeout(cfg, dial, 0)
}

func NewWithTimeout(cfg *config.Config, timeout time.Duration) *Prober {
	return NewWithDialerTimeout(cfg, nil, timeout)
}

func NewWithDialerTimeout(cfg *config.Config, dial DialFunc, timeout time.Duration) *Prober {
	if timeout <= 0 {
		timeout = cfg.ProbeTimeout()
	}
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: timeout,
	}
	if dial != nil {
		transport.Proxy = nil
		transport.DialContext = dial
	}
	return &Prober{
		client: &http.Client{
			Timeout:   timeout,
			Transport: transport,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 5 {
					return http.ErrUseLastResponse
				}
				return nil
			},
		},
	}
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
	r := Result{Name: t.Name, URL: t.URL}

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

func AllOK(results []Result) bool {
	if len(results) == 0 {
		return false
	}
	for _, r := range results {
		if !r.OK {
			return false
		}
	}
	return true
}
