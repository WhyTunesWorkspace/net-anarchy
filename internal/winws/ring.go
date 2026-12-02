package winws

import "sync"

// Ring is a fixed-size in-memory log buffer.
type Ring struct {
	mu    sync.Mutex
	max   int
	lines []string
}

func NewRing(max int) *Ring {
	if max <= 0 {
		max = 500
	}
	return &Ring{max: max}
}

func (r *Ring) Add(line string) {
	if line == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lines = append(r.lines, line)
	if len(r.lines) > r.max {
		copy(r.lines, r.lines[len(r.lines)-r.max:])
		r.lines = r.lines[:r.max]
	}
}

func (r *Ring) Lines() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, len(r.lines))
	copy(out, r.lines)
	return out
}
