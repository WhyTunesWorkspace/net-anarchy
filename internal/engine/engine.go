package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/WhyTunesWorkspace/net-anarchy/internal/config"
	"github.com/WhyTunesWorkspace/net-anarchy/internal/probe"
	"github.com/WhyTunesWorkspace/net-anarchy/internal/strategy"
	"github.com/WhyTunesWorkspace/net-anarchy/internal/tunnel"
	"github.com/WhyTunesWorkspace/net-anarchy/internal/winws"
)

type TestResult struct {
	StrategyID string         `json:"strategy_id"`
	Name       string         `json:"name"`
	OK         bool           `json:"ok"`
	Score      int            `json:"score"`
	Results    []probe.Result `json:"results,omitempty"`
	Error      string         `json:"error,omitempty"`
	DurationMS int64          `json:"duration_ms"`
}

type TestProgress struct {
	Active       bool      `json:"active"`
	Parallel     bool      `json:"parallel"`
	TargetID     string    `json:"target_id,omitempty"`
	TargetName   string    `json:"target_name,omitempty"`
	StrategyID   string    `json:"strategy_id,omitempty"`
	StrategyName string    `json:"strategy_name,omitempty"`
	Done         int       `json:"done"`
	Total        int       `json:"total"`
	Started      time.Time `json:"started,omitempty"`
}

type TargetStatus struct {
	ID             string         `json:"id"`
	Name           string         `json:"name"`
	URL            string         `json:"url"`
	Domains        []string       `json:"domains"`
	Enabled        bool           `json:"enabled"`
	Mode           string         `json:"mode"`
	StrategyID     string         `json:"strategy_id,omitempty"`
	StrategyName   string         `json:"strategy_name,omitempty"`
	ProcessRunning bool           `json:"process_running"`
	LastCheck      time.Time      `json:"last_check,omitempty"`
	Results        []probe.Result `json:"results,omitempty"`
	FailingStreak  int            `json:"failing_streak"`
	LastError      string         `json:"last_error,omitempty"`
	Testing        bool           `json:"testing"`
	LastTest       []TestResult   `json:"last_test,omitempty"`
}

type Status struct {
	Running       bool           `json:"running"`
	AutoSwitch    bool           `json:"auto_switch"`
	Tunnel        tunnel.Status  `json:"tunnel"`
	Targets       []TargetStatus `json:"targets"`
	StrategyCount int            `json:"strategy_count"`
	WinwsPath     string         `json:"winws_path"`
	WinwsExists   bool           `json:"winws_exists"`
	ExePath       string         `json:"exe_path"`
	ConfigPath    string         `json:"config_path,omitempty"`
	TestProgress  TestProgress   `json:"test_progress"`
}

type targetState struct {
	cfg      config.Target
	manager  *winws.Manager
	strategy *strategy.Strategy
	status   TargetStatus
	testing  bool
}

type Engine struct {
	mu           sync.RWMutex
	cfg          *config.Config
	prober       *probe.Prober
	testProber   *probe.Prober
	tunnelProber *probe.Prober
	tunnelTest   *probe.Prober
	catalog      []strategy.Strategy
	targets      map[string]*targetState
	order        []string
	tunnel       *tunnel.Server
	selected     map[string]string
	cancel       context.CancelFunc
	testCancel   context.CancelFunc
	running      bool
	testing      bool
	progress     TestProgress
}

func New(cfg *config.Config) *Engine {
	e := &Engine{
		cfg:        cfg,
		prober:     probe.NewWithDoH(cfg, 0),
		testProber: probe.NewWithDoH(cfg, cfg.TestProbeTimeout()),
		catalog:    strategy.DefaultCatalog(),
		targets:    map[string]*targetState{},
		selected:   map[string]string{},
	}
	e.loadSelected()
	for _, t := range cfg.Targets {
		e.initTargetLocked(t)
	}
	e.tunnel = tunnel.New(cfg.Tunnel, e.shouldTunnel)
	e.tunnelProber = probe.NewWithDialer(cfg, e.tunnel.DialContext)
	e.tunnelTest = probe.NewWithDialerTimeout(cfg, e.tunnel.DialContext, cfg.TestProbeTimeout())
	return e
}

func (e *Engine) initTargetLocked(t config.Target) {
	if t.ID == "" {
		t.ID = strings.ToLower(strings.ReplaceAll(t.Name, " ", "-"))
	}
	mgr := winws.New(e.cfg.WinwsPath)
	st := &targetState{
		cfg:     t,
		manager: mgr,
		status: TargetStatus{
			ID:      t.ID,
			Name:    t.Name,
			URL:     t.URL,
			Domains: append([]string(nil), t.Domains...),
			Enabled: t.Enabled,
			Mode:    t.Mode,
		},
	}
	if t.Mode == "tunnel" {
		st.status.StrategyName = "tunnel"
	}
	if t.Mode != "tunnel" {
		if id := e.selected[t.ID]; id != "" {
			if s, ok := e.findStrategy(id); ok {
				st.strategy = &s
				st.status.StrategyID = s.ID
				st.status.StrategyName = s.Name
			}
		}
		if st.strategy == nil && t.StrategyID != "" {
			if s, ok := e.findStrategy(t.StrategyID); ok {
				st.strategy = &s
				st.status.StrategyID = s.ID
				st.status.StrategyName = s.Name
			}
		}
	}
	e.targets[t.ID] = st
	e.order = append(e.order, t.ID)
}

func (e *Engine) Start(ctx context.Context) {
	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return
	}
	loopCtx, cancel := context.WithCancel(ctx)
	e.cancel = cancel
	e.running = true
	ids := append([]string(nil), e.order...)
	autoStart := e.cfg.AutoStart
	tunnelEnabled := e.cfg.Tunnel.Enabled
	e.mu.Unlock()

	if tunnelEnabled {
		if err := e.tunnel.Start(); err != nil {
			log.Printf("[engine] tunnel start failed: %v", err)
		}
	}

	if autoStart {
		for _, id := range ids {
			if err := e.startTargetIfAuto(id); err != nil {
				log.Printf("[engine] autostart %s failed: %v", id, err)
			}
		}
	}

	go e.loop(loopCtx)
}

func (e *Engine) Stop() {
	e.mu.Lock()
	cancel := e.cancel
	e.cancel = nil
	e.running = false
	e.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	e.mu.Lock()
	for _, st := range e.targets {
		_ = st.manager.Stop()
		st.status.ProcessRunning = false
	}
	e.mu.Unlock()
	e.tunnel.Stop()
}

func (e *Engine) loop(ctx context.Context) {
	e.runCycle(ctx)
	ticker := time.NewTicker(e.cfg.CheckInterval())
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e.runCycle(ctx)
		}
	}
}

func (e *Engine) runCycle(ctx context.Context) {
	e.mu.RLock()
	ids := append([]string(nil), e.order...)
	auto := e.cfg.AutoSwitch
	threshold := e.cfg.FailThreshold
	testing := e.testing
	e.mu.RUnlock()

	var needSwitch []string
	for _, id := range ids {
		e.mu.RLock()
		st := e.targets[id]
		var target config.Target
		var mode string
		if st != nil {
			target = st.cfg
			mode = st.cfg.Mode
		}
		e.mu.RUnlock()
		if st == nil || !target.Enabled {
			continue
		}

		var results []probe.Result
		if mode == "tunnel" {
			results = e.tunnelProber.ProbeTargets(ctx, []config.Target{target})
		} else {
			results = e.prober.ProbeTargets(ctx, []config.Target{target})
		}
		ok := probe.AllOK(results)

		e.mu.Lock()
		st.status.Results = results
		st.status.LastCheck = time.Now()
		if ok {
			st.status.FailingStreak = 0
			st.status.LastError = ""
		} else {
			st.status.FailingStreak++
			st.status.LastError = "service is unreachable"
		}
		if auto && !ok && st.status.FailingStreak >= threshold && !testing && !st.testing {
			needSwitch = append(needSwitch, id)
		}
		e.mu.Unlock()
	}

	for _, id := range needSwitch {
		e.autoSelectTarget(ctx, id)
	}
}

func (e *Engine) startTargetIfAuto(id string) error {
	e.mu.RLock()
	st := e.targets[id]
	e.mu.RUnlock()
	if st == nil || !st.cfg.Enabled {
		return nil
	}
	if st.cfg.Mode == "tunnel" {
		return nil
	}
	s := st.strategy
	if s == nil && len(e.catalog) > 0 {
		s = &e.catalog[0]
	}
	if s == nil {
		return fmt.Errorf("empty strategy catalog")
	}
	return e.activateTarget(st, *s)
}

func (e *Engine) autoSelectTarget(ctx context.Context, id string) {
	e.mu.Lock()
	st := e.targets[id]
	if st == nil || st.testing || e.testing {
		e.mu.Unlock()
		return
	}
	st.testing = true
	st.status.Testing = true
	mode := st.cfg.Mode
	e.mu.Unlock()
	defer func() {
		e.mu.Lock()
		st.testing = false
		st.status.Testing = false
		e.mu.Unlock()
	}()

	if mode == "tunnel" {
		results := e.tunnelTest.ProbeTargets(ctx, []config.Target{st.cfg})
		e.mu.Lock()
		st.status.Results = results
		st.status.LastCheck = time.Now()
		if probe.AllOK(results) {
			st.status.FailingStreak = 0
			st.status.LastError = ""
		} else {
			st.status.LastError = "tunnel probe failed"
		}
		e.mu.Unlock()
		return
	}

	for _, s := range e.testableCatalog(st.cfg.ID) {
		if ctx.Err() != nil {
			return
		}
		tr := e.tryStrategy(ctx, st, s)
		e.appendTest(st, tr)
		if tr.OK {
			if err := e.activateTarget(st, s); err == nil {
				e.selectStrategy(st, s)
				log.Printf("[engine] %s selected strategy %s", st.cfg.Name, s.Name)
			}
			return
		}
	}

	e.mu.Lock()
	st.status.LastError = "no strategy passed for " + st.cfg.Name
	st.status.ProcessRunning = false
	e.mu.Unlock()
	_ = st.manager.Stop()
}

func (e *Engine) tryStrategy(ctx context.Context, st *targetState, s strategy.Strategy) TestResult {
	start := time.Now()
	tr := TestResult{StrategyID: s.ID, Name: s.Name}
	if err := e.activateTarget(st, s); err != nil {
		tr.Error = err.Error()
		tr.DurationMS = time.Since(start).Milliseconds()
		return tr
	}
	defer func() {
		_ = st.manager.Stop()
		e.mu.Lock()
		st.status.ProcessRunning = false
		e.mu.Unlock()
	}()

	select {
	case <-time.After(e.cfg.TestStartDelay()):
	case <-ctx.Done():
		tr.Error = ctx.Err().Error()
		tr.DurationMS = time.Since(start).Milliseconds()
		return tr
	}

	results := e.testProber.ProbeTargets(ctx, []config.Target{st.cfg})
	tr.Results = results
	tr.OK = probe.AllOK(results)
	tr.Score = score(results)
	tr.DurationMS = time.Since(start).Milliseconds()
	return tr
}

func score(results []probe.Result) int {
	total := 0
	for _, r := range results {
		if r.OK {
			total += 100
			if r.LatencyMS > 0 {
				total -= int(r.LatencyMS / 50)
			}
		}
	}
	if total < 0 {
		return 0
	}
	return total
}

func (e *Engine) activateTarget(st *targetState, s strategy.Strategy) error {
	_ = st.manager.Stop()
	e.mu.Lock()
	st.status.ProcessRunning = false
	e.mu.Unlock()

	if st.cfg.Mode == "tunnel" {
		e.mu.Lock()
		st.strategy = nil
		st.status.StrategyID = ""
		st.status.StrategyName = "tunnel"
		st.status.LastError = ""
		st.status.FailingStreak = 0
		e.mu.Unlock()
		return nil
	}

	hostlist, err := e.writeHostlist(st.cfg)
	if err != nil {
		e.setTargetError(st, err)
		return err
	}
	binDir := filepath.Dir(e.cfg.WinwsPath)
	args := make([]string, 0, len(s.Args)+3)
	for _, a := range s.Args {
		if a == "{HOSTLIST}" {
			args = append(args, "--hostlist="+hostlist)
			continue
		}
		args = append(args, strings.ReplaceAll(a, "{BIN}", binDir))
	}
	if !containsPlaceholder(s.Args, "{HOSTLIST}") {
		args = append(args, "--hostlist="+hostlist)
	}
	args = append(args, e.cfg.WinwsExtraArgs...)
	if err := st.manager.Start(args); err != nil {
		e.setTargetError(st, err)
		return err
	}
	cp := s
	e.mu.Lock()
	st.strategy = &cp
	st.status.StrategyID = s.ID
	st.status.StrategyName = s.Name
	st.status.ProcessRunning = true
	st.status.LastError = ""
	st.status.FailingStreak = 0
	e.mu.Unlock()
	return nil
}

func containsPlaceholder(args []string, placeholder string) bool {
	for _, a := range args {
		if a == placeholder {
			return true
		}
	}
	return false
}

func (e *Engine) writeHostlist(t config.Target) (string, error) {
	domains := t.Domains
	if len(domains) == 0 {
		domains = config.DomainsFromURL(t.URL)
	}
	dir := filepath.Join(e.cfg.DataDir, "hostlists")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, t.ID+".txt")
	var b strings.Builder
	for _, d := range domains {
		b.WriteString(d)
		b.WriteByte('\n')
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func (e *Engine) setTargetError(st *targetState, err error) {
	e.mu.Lock()
	st.status.LastError = err.Error()
	st.status.ProcessRunning = false
	e.mu.Unlock()
}

func (e *Engine) selectStrategy(st *targetState, s strategy.Strategy) {
	if st.cfg.Mode == "tunnel" {
		return
	}
	e.mu.Lock()
	cp := s
	st.strategy = &cp
	e.selected[st.cfg.ID] = s.ID
	st.status.StrategyID = s.ID
	st.status.StrategyName = s.Name
	st.status.FailingStreak = 0
	st.status.LastError = ""
	e.mu.Unlock()
	e.saveSelected()
}

func (e *Engine) appendTest(st *targetState, tr TestResult) {
	e.mu.Lock()
	defer e.mu.Unlock()
	st.status.LastTest = append(st.status.LastTest, tr)
	if len(st.status.LastTest) > 30 {
		st.status.LastTest = st.status.LastTest[len(st.status.LastTest)-30:]
	}
}

func (e *Engine) StartTarget(id, strategyID string) error {
	e.mu.RLock()
	st := e.targets[id]
	e.mu.RUnlock()
	if st == nil {
		return fmt.Errorf("unknown target %q", id)
	}
	if st.cfg.Mode == "tunnel" {
		_ = st.manager.Stop()
		e.mu.Lock()
		st.strategy = nil
		st.status.StrategyID = ""
		st.status.StrategyName = "tunnel"
		st.status.ProcessRunning = false
		st.status.LastError = ""
		st.status.FailingStreak = 0
		e.mu.Unlock()
		return nil
	}
	var s *strategy.Strategy
	if strategyID != "" {
		found, ok := e.findStrategy(strategyID)
		if !ok {
			return fmt.Errorf("unknown strategy %q", strategyID)
		}
		s = &found
	} else {
		s = st.strategy
	}
	if s == nil && len(e.catalog) > 0 {
		s = &e.catalog[0]
	}
	if s == nil {
		return fmt.Errorf("empty strategy catalog")
	}
	if err := e.activateTarget(st, *s); err != nil {
		return err
	}
	e.selectStrategy(st, *s)
	return nil
}

func (e *Engine) StopTarget(id string) error {
	e.mu.RLock()
	st := e.targets[id]
	e.mu.RUnlock()
	if st == nil {
		return fmt.Errorf("unknown target %q", id)
	}
	err := st.manager.Stop()
	e.mu.Lock()
	st.status.ProcessRunning = false
	e.mu.Unlock()
	return err
}

func (e *Engine) StopAllTargets() {
	e.CancelTest()
	e.mu.RLock()
	states := make([]*targetState, 0, len(e.targets))
	for _, st := range e.targets {
		states = append(states, st)
	}
	e.mu.RUnlock()
	for _, st := range states {
		_ = st.manager.Stop()
	}
	e.mu.Lock()
	for _, st := range states {
		st.status.ProcessRunning = false
	}
	e.mu.Unlock()
}

func (e *Engine) CancelTest() {
	e.mu.Lock()
	cancel := e.testCancel
	e.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// KillAll stops managed winws processes, the tunnel, orphan winws processes and
// the WinDivert kernel driver. It is used before installing an update, because
// WinDivert64.sys cannot be replaced while the driver is loaded.
func (e *Engine) KillAll() {
	e.StopAllTargets()
	e.StopTunnel()
	_ = exec.Command("taskkill", "/F", "/IM", "winws.exe", "/T").Run()
	for _, svc := range []string{"WinDivert", "WinDivert1.4", "WinDivert64"} {
		_ = exec.Command("sc.exe", "stop", svc).Run()
	}
}

func (e *Engine) setProgress(target config.Target, s strategy.Strategy) {
	e.mu.Lock()
	e.progress.TargetID = target.ID
	e.progress.TargetName = target.Name
	e.progress.StrategyID = s.ID
	e.progress.StrategyName = s.Name
	e.mu.Unlock()
}

func (e *Engine) bumpProgress() {
	e.mu.Lock()
	e.progress.Done++
	e.mu.Unlock()
}

func (e *Engine) RunTestAll(ctx context.Context) []TestResult {
	ctx, cancel := context.WithCancel(ctx)
	e.mu.Lock()
	if e.testing {
		e.mu.Unlock()
		cancel()
		return nil
	}
	e.testing = true
	e.testCancel = cancel
	e.progress = TestProgress{Active: true, Started: time.Now()}
	total := 0
	enabled := 0
	for _, id := range e.order {
		st := e.targets[id]
		if st == nil || !st.cfg.Enabled {
			continue
		}
		enabled++
		if st.cfg.Mode == "tunnel" {
			total++
		} else {
			total += len(e.testableCatalog(st.cfg.ID))
		}
	}
	e.progress.Total = total
	e.progress.Parallel = enabled > 1
	ids := append([]string(nil), e.order...)
	e.mu.Unlock()

	defer func() {
		cancel()
		e.mu.Lock()
		e.testing = false
		e.testCancel = nil
		e.progress.Active = false
		e.mu.Unlock()
	}()

	var out []TestResult
	var outMu sync.Mutex
	var wg sync.WaitGroup

	for _, id := range ids {
		if ctx.Err() != nil {
			break
		}
		e.mu.RLock()
		st := e.targets[id]
		var target config.Target
		if st != nil {
			target = st.cfg
		}
		e.mu.RUnlock()
		if st == nil || !target.Enabled {
			continue
		}

		wg.Add(1)
		go func(st *targetState, target config.Target) {
			defer wg.Done()
			e.mu.Lock()
			st.testing = true
			st.status.Testing = true
			e.mu.Unlock()
			defer func() {
				e.mu.Lock()
				st.testing = false
				st.status.Testing = false
				e.mu.Unlock()
			}()

			var local []TestResult
			if target.Mode == "tunnel" {
				e.setProgress(target, strategy.Strategy{ID: "tunnel", Name: "tunnel"})
				results := e.tunnelTest.ProbeTargets(ctx, []config.Target{target})
				tr := TestResult{StrategyID: "tunnel", Name: "Tunnel", Results: results, OK: probe.AllOK(results), Score: score(results)}
				e.appendTest(st, tr)
				local = append(local, tr)
				e.bumpProgress()
			} else {
				var bestStrategy *strategy.Strategy
				var bestTest TestResult
				for _, s := range e.testableCatalog(target.ID) {
					if ctx.Err() != nil {
						break
					}
					e.setProgress(target, s)
					tr := e.tryStrategy(ctx, st, s)
					e.appendTest(st, tr)
					local = append(local, tr)
					e.bumpProgress()
					if tr.OK && (bestStrategy == nil || tr.Score > bestTest.Score) {
						cp := s
						bestStrategy = &cp
						bestTest = tr
					}
				}
				if bestStrategy != nil {
					if err := e.activateTarget(st, *bestStrategy); err == nil {
						e.selectStrategy(st, *bestStrategy)
					}
				}
			}

			outMu.Lock()
			out = append(out, local...)
			outMu.Unlock()
		}(st, target)
	}

	wg.Wait()
	if ctx.Err() == nil {
		e.restoreSelected()
	}
	return out
}

func (e *Engine) RunTestTarget(ctx context.Context, id string) []TestResult {
	ctx, cancel := context.WithCancel(ctx)
	e.mu.Lock()
	if e.testing {
		e.mu.Unlock()
		cancel()
		return nil
	}
	st := e.targets[id]
	if st == nil {
		e.mu.Unlock()
		cancel()
		return nil
	}
	e.testing = true
	e.testCancel = cancel
	total := len(e.testableCatalog(id))
	if st.cfg.Mode == "tunnel" {
		total = 1
	}
	e.progress = TestProgress{Active: true, Total: total, TargetID: id, TargetName: st.cfg.Name, Started: time.Now()}
	e.mu.Unlock()
	defer func() {
		cancel()
		e.mu.Lock()
		e.testing = false
		e.testCancel = nil
		e.progress.Active = false
		e.mu.Unlock()
	}()

	var out []TestResult
	e.mu.Lock()
	st.testing = true
	st.status.Testing = true
	e.mu.Unlock()
	defer func() {
		e.mu.Lock()
		st.testing = false
		st.status.Testing = false
		e.mu.Unlock()
	}()

	if st.cfg.Mode == "tunnel" {
		results := e.tunnelTest.ProbeTargets(ctx, []config.Target{st.cfg})
		tr := TestResult{StrategyID: "tunnel", Name: "Tunnel", Results: results, OK: probe.AllOK(results), Score: score(results)}
		e.appendTest(st, tr)
		out = append(out, tr)
	} else {
		var bestStrategy *strategy.Strategy
		var bestTest TestResult
		for i, s := range e.testableCatalog(st.cfg.ID) {
			if ctx.Err() != nil {
				break
			}
			e.mu.Lock()
			e.progress.StrategyID = s.ID
			e.progress.StrategyName = s.Name
			e.progress.Done = i
			e.mu.Unlock()
			tr := e.tryStrategy(ctx, st, s)
			e.appendTest(st, tr)
			out = append(out, tr)
			e.mu.Lock()
			e.progress.Done = i + 1
			e.mu.Unlock()
			if tr.OK && (bestStrategy == nil || tr.Score > bestTest.Score) {
				cp := s
				bestStrategy = &cp
				bestTest = tr
			}
		}
		if bestStrategy != nil {
			if err := e.activateTarget(st, *bestStrategy); err == nil {
				e.selectStrategy(st, *bestStrategy)
			}
		}
	}
	if ctx.Err() == nil {
		e.restoreSelectedTarget(st)
	}
	return out
}

func (e *Engine) restoreSelected() {
	e.mu.RLock()
	ids := append([]string(nil), e.order...)
	e.mu.RUnlock()
	for _, id := range ids {
		e.mu.RLock()
		st := e.targets[id]
		e.mu.RUnlock()
		if st != nil {
			e.restoreSelectedTarget(st)
		}
	}
}

func (e *Engine) restoreSelectedTarget(st *targetState) {
	if !st.cfg.Enabled {
		return
	}
	if st.cfg.Mode == "tunnel" {
		return
	}
	s := st.strategy
	if s == nil {
		_ = st.manager.Stop()
		e.mu.Lock()
		st.status.ProcessRunning = false
		e.mu.Unlock()
		return
	}
	_ = e.activateTarget(st, *s)
}

func (e *Engine) SetAutoSwitch(enabled bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.cfg.AutoSwitch = enabled
}

func (e *Engine) Status() Status {
	e.mu.RLock()
	defer e.mu.RUnlock()
	s := Status{
		Running:       e.running,
		AutoSwitch:    e.cfg.AutoSwitch,
		StrategyCount: len(e.catalog),
		WinwsPath:     e.cfg.WinwsPath,
		TestProgress:  e.progress,
	}
	if exe, err := os.Executable(); err == nil {
		s.ExePath = exe
	}
	if _, err := os.Stat(e.cfg.WinwsPath); err == nil {
		s.WinwsExists = true
	}
	if e.tunnel != nil {
		s.Tunnel = e.tunnel.Status()
	}
	for _, id := range e.order {
		st := e.targets[id]
		if st == nil {
			continue
		}
		ts := st.status
		ts.ProcessRunning = st.manager.Running()
		ts.Testing = st.testing
		if st.strategy != nil {
			ts.StrategyID = st.strategy.ID
			ts.StrategyName = st.strategy.Name
		}
		ts.Domains = append([]string(nil), st.status.Domains...)
		ts.Results = append([]probe.Result(nil), st.status.Results...)
		ts.LastTest = append([]TestResult(nil), st.status.LastTest...)
		s.Targets = append(s.Targets, ts)
	}
	return s
}

func (e *Engine) Catalog() []strategy.Strategy {
	out := make([]strategy.Strategy, len(e.catalog))
	copy(out, e.catalog)
	return out
}

func (e *Engine) Logs(targetID string) []string {
	if targetID != "" {
		e.mu.RLock()
		st := e.targets[targetID]
		e.mu.RUnlock()
		if st == nil {
			return nil
		}
		return st.manager.Logs()
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	var out []string
	for _, id := range e.order {
		st := e.targets[id]
		if st == nil {
			continue
		}
		lines := st.manager.Logs()
		for _, line := range lines {
			out = append(out, "["+id+"] "+line)
		}
	}
	if len(out) > 600 {
		out = out[len(out)-600:]
	}
	return out
}

func (e *Engine) Config() *config.Config { return e.cfg }

func (e *Engine) AddTarget(t config.Target) config.Target {
	e.mu.Lock()
	defer e.mu.Unlock()
	added := e.cfg.AddTarget(t)
	e.initTargetLocked(added)
	return added
}

func (e *Engine) RemoveTarget(id string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	st := e.targets[id]
	if st == nil {
		return false
	}
	_ = st.manager.Stop()
	delete(e.targets, id)
	for i, v := range e.order {
		if v == id {
			e.order = append(e.order[:i], e.order[i+1:]...)
			break
		}
	}
	delete(e.selected, id)
	ok := e.cfg.RemoveTarget(id)
	e.saveSelected()
	return ok
}

func (e *Engine) TunnelStatus() tunnel.Status { return e.tunnel.Status() }

func (e *Engine) StartTunnel() error { return e.tunnel.Start() }

func (e *Engine) StopTunnel() { e.tunnel.Stop() }

func (e *Engine) SetTunnelConfig(c config.TunnelConfig) {
	e.mu.Lock()
	e.cfg.Tunnel = c
	e.mu.Unlock()
	e.tunnel.SetConfig(c)
}

func (e *Engine) PAC() string {
	e.mu.RLock()
	var domains []string
	for _, id := range e.order {
		st := e.targets[id]
		if st == nil || !st.cfg.Enabled || st.cfg.Mode != "tunnel" {
			continue
		}
		domains = append(domains, st.cfg.Domains...)
	}
	listen := e.cfg.Tunnel.ListenAddr
	e.mu.RUnlock()
	return e.tunnel.PACFor(domains, listen)
}

func (e *Engine) shouldTunnel(host string) bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	for _, id := range e.order {
		st := e.targets[id]
		if st == nil || !st.cfg.Enabled || st.cfg.Mode != "tunnel" {
			continue
		}
		for _, d := range st.cfg.Domains {
			if host == d || strings.HasSuffix(host, "."+d) {
				return true
			}
		}
	}
	return false
}

func (e *Engine) testableCatalog(targetID string) []strategy.Strategy {
	return strategy.Filter(e.catalog, targetID)
}

func (e *Engine) CatalogFor(targetID string) []strategy.Strategy {
	return e.testableCatalog(targetID)
}

func (e *Engine) findStrategy(id string) (strategy.Strategy, bool) {
	for _, s := range e.catalog {
		if s.ID == id {
			return s, true
		}
	}
	return strategy.Strategy{}, false
}

func (e *Engine) selectedPath() string {
	return filepath.Join(e.cfg.DataDir, "strategies.json")
}

func (e *Engine) loadSelected() {
	b, err := os.ReadFile(e.selectedPath())
	if err != nil {
		return
	}
	var v struct {
		Strategies map[string]string `json:"strategies"`
	}
	if json.Unmarshal(b, &v) == nil && v.Strategies != nil {
		e.selected = v.Strategies
	}
}

func (e *Engine) saveSelected() {
	if err := os.MkdirAll(e.cfg.DataDir, 0o755); err != nil {
		return
	}
	b, err := json.MarshalIndent(map[string]any{"strategies": e.selected}, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(e.selectedPath(), append(b, '\n'), 0o644)
}
