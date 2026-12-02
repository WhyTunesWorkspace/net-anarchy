package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/WhyTunesWorkspace/net-anarchy/internal/config"
	"github.com/WhyTunesWorkspace/net-anarchy/internal/probe"
	"github.com/WhyTunesWorkspace/net-anarchy/internal/strategy"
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

type Status struct {
	Running          bool               `json:"running"`
	ProcessRunning   bool               `json:"process_running"`
	Testing          bool               `json:"testing"`
	AutoSwitch       bool               `json:"auto_switch"`
	Current          *strategy.Strategy `json:"current,omitempty"`
	SelectedID       string             `json:"selected_id,omitempty"`
	LastCheck        time.Time          `json:"last_check,omitempty"`
	Results          []probe.Result     `json:"results,omitempty"`
	FailingStreak    int                `json:"failing_streak"`
	LastError        string             `json:"last_error,omitempty"`
	StrategyCount    int                `json:"strategy_count"`
	WinwsPath        string             `json:"winws_path"`
	ProcessStartedAt time.Time          `json:"process_started_at,omitempty"`
	LastTest         []TestResult       `json:"last_test,omitempty"`
}

type Engine struct {
	mu       sync.RWMutex
	cfg      *config.Config
	prober   *probe.Prober
	catalog  []strategy.Strategy
	winws    *winws.Manager
	current  *strategy.Strategy
	selected string
	status   Status
	cancel   context.CancelFunc
	running  bool
	testing  bool
}

func New(cfg *config.Config) *Engine {
	e := &Engine{
		cfg:     cfg,
		prober:  probe.New(cfg),
		catalog: strategy.DefaultCatalog(),
		winws:   winws.New(cfg.WinwsPath),
		status: Status{
			AutoSwitch:    cfg.AutoSwitch,
			StrategyCount: len(strategy.DefaultCatalog()),
			WinwsPath:     cfg.WinwsPath,
		},
	}
	e.loadSelected()
	return e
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
	autoStart := e.cfg.AutoStart
	selected := e.current
	e.mu.Unlock()

	if autoStart {
		if selected != nil {
			if err := e.activate(*selected); err != nil {
				log.Printf("[engine] autostart failed: %v", err)
			}
		} else if len(e.catalog) > 0 {
			if err := e.activate(e.catalog[0]); err != nil {
				log.Printf("[engine] autostart failed: %v", err)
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
	_ = e.winws.Stop()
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
	results := e.prober.ProbeTargets(ctx, e.cfg.Targets)
	ok := probe.AllCriticalOK(e.cfg.Targets, results)
	now := time.Now()

	e.mu.Lock()
	e.status.Results = results
	e.status.LastCheck = now
	if ok {
		e.status.FailingStreak = 0
		e.status.LastError = ""
	} else {
		e.status.FailingStreak++
		e.status.LastError = "one or more critical targets are unreachable"
	}
	needSwitch := e.cfg.AutoSwitch && !ok && e.status.FailingStreak >= e.cfg.FailThreshold && !e.testing
	streak := e.status.FailingStreak
	e.mu.Unlock()

	if needSwitch {
		log.Printf("[engine] critical targets failing (streak=%d), attempting auto-switch", streak)
		e.autoSelect(ctx)
	}
}

func (e *Engine) autoSelect(ctx context.Context) {
	e.mu.Lock()
	if e.testing {
		e.mu.Unlock()
		return
	}
	e.testing = true
	e.status.Testing = true
	e.mu.Unlock()
	defer func() {
		e.mu.Lock()
		e.testing = false
		e.status.Testing = false
		e.mu.Unlock()
	}()

	for _, s := range e.catalog {
		if ctx.Err() != nil {
			return
		}
		tr := e.tryStrategy(ctx, s)
		e.appendTest(tr)
		if tr.OK {
			if err := e.activate(s); err != nil {
				log.Printf("[engine] failed to activate selected strategy %s: %v", s.ID, err)
				continue
			}
			e.selectCurrent(s)
			log.Printf("[engine] strategy selected: %s", s.Name)
			return
		}
	}

	e.mu.Lock()
	e.status.LastError = "no strategy passed all critical checks"
	e.mu.Unlock()
	log.Printf("[engine] no strategy passed all critical checks")
}

func (e *Engine) tryStrategy(ctx context.Context, s strategy.Strategy) TestResult {
	start := time.Now()
	tr := TestResult{StrategyID: s.ID, Name: s.Name}
	if err := e.activate(s); err != nil {
		tr.Error = err.Error()
		tr.DurationMS = time.Since(start).Milliseconds()
		return tr
	}
	defer func() {
		_ = e.winws.Stop()
		e.mu.Lock()
		e.status.ProcessRunning = false
		e.mu.Unlock()
	}()

	select {
	case <-time.After(e.cfg.StartDelay()):
	case <-ctx.Done():
		tr.Error = ctx.Err().Error()
		tr.DurationMS = time.Since(start).Milliseconds()
		return tr
	}

	results := e.prober.ProbeTargets(ctx, e.cfg.Targets)
	tr.Results = results
	tr.OK = probe.AllCriticalOK(e.cfg.Targets, results)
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

func (e *Engine) appendTest(tr TestResult) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.status.LastTest = append(e.status.LastTest, tr)
	if len(e.status.LastTest) > 50 {
		e.status.LastTest = e.status.LastTest[len(e.status.LastTest)-50:]
	}
}

func (e *Engine) activate(s strategy.Strategy) error {
	args := append([]string(nil), s.Args...)
	args = append(args, e.cfg.WinwsExtraArgs...)
	if err := e.winws.Start(args); err != nil {
		e.mu.Lock()
		e.status.LastError = err.Error()
		e.mu.Unlock()
		return err
	}
	cp := s
	e.mu.Lock()
	e.current = &cp
	e.status.Current = &cp
	e.status.ProcessRunning = true
	e.status.LastError = ""
	e.status.FailingStreak = 0
	e.mu.Unlock()
	return nil
}

func (e *Engine) selectCurrent(s strategy.Strategy) {
	e.mu.Lock()
	cp := s
	e.current = &cp
	e.selected = s.ID
	e.status.Current = &cp
	e.status.SelectedID = s.ID
	e.status.FailingStreak = 0
	e.status.LastError = ""
	e.mu.Unlock()
	e.saveSelected(s.ID)
}

func (e *Engine) StartStrategy(id string) error {
	for _, s := range e.catalog {
		if s.ID == id {
			if err := e.activate(s); err != nil {
				return err
			}
			e.selectCurrent(s)
			return nil
		}
	}
	return fmt.Errorf("unknown strategy %q", id)
}

func (e *Engine) StopStrategy() error {
	err := e.winws.Stop()
	e.mu.Lock()
	e.status.ProcessRunning = false
	e.mu.Unlock()
	return err
}

func (e *Engine) RunTestAll(ctx context.Context) []TestResult {
	e.mu.Lock()
	if e.testing {
		e.mu.Unlock()
		return nil
	}
	e.testing = true
	e.status.Testing = true
	e.mu.Unlock()
	defer func() {
		e.mu.Lock()
		e.testing = false
		e.status.Testing = false
		e.mu.Unlock()
	}()

	out := make([]TestResult, 0, len(e.catalog))
	for _, s := range e.catalog {
		if ctx.Err() != nil {
			break
		}
		tr := e.tryStrategy(ctx, s)
		out = append(out, tr)
		e.appendTest(tr)
	}

	// Restore the selected strategy, if any.
	e.mu.RLock()
	selectedID := e.selected
	e.mu.RUnlock()
	if selectedID != "" {
		for _, s := range e.catalog {
			if s.ID == selectedID {
				if err := e.activate(s); err == nil {
					e.mu.Lock()
					e.status.ProcessRunning = true
					e.mu.Unlock()
				}
				break
			}
		}
	}
	return out
}

func (e *Engine) SetAutoSwitch(enabled bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.cfg.AutoSwitch = enabled
	e.status.AutoSwitch = enabled
}

func (e *Engine) Status() Status {
	e.mu.RLock()
	s := e.status
	if e.current != nil {
		cur := *e.current
		s.Current = &cur
	}
	s.Running = e.running
	s.ProcessRunning = e.winws.Running()
	s.StrategyCount = len(e.catalog)
	s.WinwsPath = e.cfg.WinwsPath
	s.AutoSwitch = e.cfg.AutoSwitch
	s.SelectedID = e.selected
	if s.ProcessRunning {
		s.ProcessStartedAt = e.winws.StartedAt()
	}
	e.mu.RUnlock()
	return s
}

func (e *Engine) Catalog() []strategy.Strategy {
	out := make([]strategy.Strategy, len(e.catalog))
	copy(out, e.catalog)
	return out
}

func (e *Engine) Logs() []string { return e.winws.Logs() }

func (e *Engine) Config() *config.Config { return e.cfg }

func (e *Engine) selectedPath() string {
	return filepath.Join(e.cfg.DataDir, "selected.json")
}

func (e *Engine) loadSelected() {
	b, err := os.ReadFile(e.selectedPath())
	if err != nil {
		return
	}
	var v struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(b, &v) != nil || v.ID == "" {
		return
	}
	for _, s := range e.catalog {
		if s.ID == v.ID {
			cp := s
			e.current = &cp
			e.selected = v.ID
			e.status.Current = &cp
			e.status.SelectedID = v.ID
			return
		}
	}
}

func (e *Engine) saveSelected(id string) {
	if err := os.MkdirAll(e.cfg.DataDir, 0o755); err != nil {
		return
	}
	b, err := json.MarshalIndent(map[string]string{"id": id}, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(e.selectedPath(), append(b, '\n'), 0o644)
}
