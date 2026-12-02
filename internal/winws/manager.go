package winws

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"
)

// Manager owns a single winws.exe process.
type Manager struct {
	mu      sync.Mutex
	path    string
	cmd     *exec.Cmd
	args    []string
	started time.Time
	done    chan struct{}
	ring    *Ring
}

func New(path string) *Manager {
	return &Manager{
		path: path,
		ring: NewRing(600),
	}
}

func (m *Manager) Path() string { return m.path }

func (m *Manager) Start(args []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.cmd != nil {
		return fmt.Errorf("winws is already running")
	}
	if _, err := os.Stat(m.path); err != nil {
		return fmt.Errorf("winws executable not found at %q: %w", m.path, err)
	}

	cmd := exec.Command(m.path, args...)
	setProcAttr(cmd)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("stderr pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start winws: %w", err)
	}

	done := make(chan struct{})
	m.cmd = cmd
	m.args = append([]string(nil), args...)
	m.started = time.Now()
	m.done = done

	m.ring.Add(fmt.Sprintf("started: %s %v", m.path, args))

	go scanPipe(stdout, m.ring, "out")
	go scanPipe(stderr, m.ring, "err")
	go func() {
		waitErr := cmd.Wait()
		if waitErr != nil {
			m.ring.Add("winws exited: " + waitErr.Error())
		} else {
			m.ring.Add("winws exited: ok")
		}
		m.mu.Lock()
		if m.cmd == cmd {
			m.cmd = nil
			m.args = nil
			m.done = nil
		}
		m.mu.Unlock()
		close(done)
	}()

	return nil
}

func (m *Manager) Stop() error {
	m.mu.Lock()
	cmd := m.cmd
	done := m.done
	m.mu.Unlock()

	if cmd == nil || cmd.Process == nil {
		return nil
	}
	_ = cmd.Process.Kill()
	if done != nil {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			return fmt.Errorf("winws did not stop within 5s")
		}
	}
	return nil
}

func (m *Manager) Running() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cmd != nil
}

func (m *Manager) Args() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.args...)
}

func (m *Manager) StartedAt() time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.started
}

func (m *Manager) Logs() []string {
	return m.ring.Lines()
}

func scanPipe(r io.Reader, ring *Ring, prefix string) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		ring.Add(time.Now().Format("15:04:05") + " [" + prefix + "] " + scanner.Text())
	}
}
