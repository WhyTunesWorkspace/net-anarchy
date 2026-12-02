package tunnel

import (
	"bufio"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/WhyTunesWorkspace/net-anarchy/internal/config"
)

type Status struct {
	Enabled     bool   `json:"enabled"`
	Running     bool   `json:"running"`
	ListenAddr  string `json:"listen_addr"`
	Upstream    string `json:"upstream"`
	LastError   string `json:"last_error,omitempty"`
	ActiveConns int    `json:"active_conns"`
}

type Server struct {
	mu       sync.Mutex
	cfg      config.TunnelConfig
	listener net.Listener
	cancel   context.CancelFunc
	wg       sync.WaitGroup
	router   func(host string) bool
	status   Status
}

func New(cfg config.TunnelConfig, router func(host string) bool) *Server {
	return &Server{
		cfg:    cfg,
		router: router,
		status: Status{
			Enabled:    cfg.Enabled,
			ListenAddr: cfg.ListenAddr,
			Upstream:   cfg.Upstream,
		},
	}
}

func (s *Server) Start() error {
	s.mu.Lock()
	if s.listener != nil {
		s.mu.Unlock()
		return nil
	}
	addr := s.cfg.ListenAddr
	if addr == "" {
		addr = "127.0.0.1:1080"
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		s.status.LastError = err.Error()
		s.mu.Unlock()
		return fmt.Errorf("tunnel listen %s: %w", addr, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.listener = ln
	s.cancel = cancel
	s.status.Running = true
	s.status.ListenAddr = addr
	s.status.LastError = ""
	s.mu.Unlock()

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		<-ctx.Done()
		_ = ln.Close()
	}()

	go s.acceptLoop(ln)
	return nil
}

func (s *Server) Stop() {
	s.mu.Lock()
	cancel := s.cancel
	ln := s.listener
	s.cancel = nil
	s.listener = nil
	s.status.Running = false
	s.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if ln != nil {
		_ = ln.Close()
	}
	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
	}
}

func (s *Server) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

func (s *Server) SetConfig(cfg config.TunnelConfig) {
	s.mu.Lock()
	s.cfg = cfg
	s.status.Enabled = cfg.Enabled
	s.status.ListenAddr = cfg.ListenAddr
	s.status.Upstream = cfg.Upstream
	s.mu.Unlock()
}

func (s *Server) acceptLoop(ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			s.handleConn(conn)
		}()
	}
}

func (s *Server) handleConn(client net.Conn) {
	defer client.Close()
	_ = client.SetDeadline(time.Now().Add(30 * time.Second))

	br := bufio.NewReader(client)
	host, port, err := socks5Handshake(br, client)
	if err != nil {
		return
	}

	useUpstream := false
	if s.router != nil {
		useUpstream = s.router(host)
	}

	var upstream net.Conn
	if useUpstream && s.cfg.Upstream != "" {
		upstream, err = s.dialUpstream(context.Background(), host, port)
	} else {
		upstream, err = (&net.Dialer{Timeout: 20 * time.Second}).Dial("tcp", net.JoinHostPort(host, port))
	}
	if err != nil {
		log.Printf("[tunnel] connect %s:%s failed: %v", host, port, err)
		socks5Reply(client, 0x05) // connection refused
		return
	}
	defer upstream.Close()
	_ = client.SetDeadline(time.Time{})

	socks5Reply(client, 0x00)
	s.mu.Lock()
	s.status.ActiveConns++
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.status.ActiveConns--
		s.mu.Unlock()
	}()

	done := make(chan struct{}, 2)
	go func() {
		_, _ = io.Copy(upstream, br)
		done <- struct{}{}
	}()
	go func() {
		_, _ = io.Copy(client, upstream)
		done <- struct{}{}
	}()
	<-done
	_ = client.Close()
	_ = upstream.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
	}
}

func socks5Handshake(br *bufio.Reader, client net.Conn) (string, string, error) {
	ver, err := br.ReadByte()
	if err != nil || ver != 5 {
		return "", "", fmt.Errorf("not socks5")
	}
	n, err := br.ReadByte()
	if err != nil {
		return "", "", err
	}
	methods := make([]byte, int(n))
	if _, err := io.ReadFull(br, methods); err != nil {
		return "", "", err
	}
	// no authentication
	if _, err := client.Write([]byte{0x05, 0x00}); err != nil {
		return "", "", err
	}
	head := make([]byte, 4)
	if _, err := io.ReadFull(br, head); err != nil {
		return "", "", err
	}
	if head[0] != 5 || head[1] != 1 {
		return "", "", fmt.Errorf("unsupported socks command")
	}
	var host string
	switch head[3] {
	case 0x01: // IPv4
		b := make([]byte, 4)
		if _, err := io.ReadFull(br, b); err != nil {
			return "", "", err
		}
		host = net.IP(b).String()
	case 0x03: // domain
		l, err := br.ReadByte()
		if err != nil {
			return "", "", err
		}
		b := make([]byte, int(l))
		if _, err := io.ReadFull(br, b); err != nil {
			return "", "", err
		}
		host = string(b)
	case 0x04: // IPv6
		b := make([]byte, 16)
		if _, err := io.ReadFull(br, b); err != nil {
			return "", "", err
		}
		host = net.IP(b).String()
	default:
		return "", "", fmt.Errorf("unsupported address type")
	}
	pb := make([]byte, 2)
	if _, err := io.ReadFull(br, pb); err != nil {
		return "", "", err
	}
	return host, strconv.Itoa(int(pb[0])<<8 | int(pb[1])), nil
}

func socks5Reply(w io.Writer, code byte) {
	_, _ = w.Write([]byte{0x05, code, 0x00, 0x01, 0, 0, 0, 0, 0, 0})
}

func (s *Server) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	if s.cfg.Upstream != "" {
		return s.dialUpstream(ctx, host, port)
	}
	return (&net.Dialer{Timeout: 20 * time.Second}).DialContext(ctx, network, addr)
}

func (s *Server) dialUpstream(ctx context.Context, host, port string) (net.Conn, error) {
	u, err := url.Parse(s.cfg.Upstream)
	if err != nil {
		return nil, fmt.Errorf("parse upstream: %w", err)
	}
	proxyAddr := u.Host
	if proxyAddr == "" {
		return nil, fmt.Errorf("upstream must include host:port")
	}
	user := ""
	pass := ""
	if u.User != nil {
		user = u.User.Username()
		pass, _ = u.User.Password()
	}
	switch strings.ToLower(u.Scheme) {
	case "socks5", "socks5h":
		return dialSOCKS5(ctx, proxyAddr, user, pass, host, port)
	case "http", "https":
		return dialHTTPConnect(ctx, proxyAddr, user, pass, host, port)
	default:
		return nil, fmt.Errorf("unsupported upstream scheme %q", u.Scheme)
	}
}

func dialSOCKS5(ctx context.Context, proxyAddr, user, pass, host, port string) (net.Conn, error) {
	conn, err := (&net.Dialer{Timeout: 20 * time.Second}).DialContext(ctx, "tcp", proxyAddr)
	if err != nil {
		return nil, err
	}
	fail := func(err error) (net.Conn, error) {
		_ = conn.Close()
		return nil, err
	}
	useAuth := user != ""
	methods := []byte{0x00}
	if useAuth {
		methods = []byte{0x00, 0x02}
	}
	req := append([]byte{0x05, byte(len(methods))}, methods...)
	if _, err := conn.Write(req); err != nil {
		return fail(err)
	}
	resp := make([]byte, 2)
	if _, err := io.ReadFull(conn, resp); err != nil {
		return fail(err)
	}
	if resp[0] != 5 || resp[1] == 0xff {
		return fail(fmt.Errorf("socks5 method negotiation failed"))
	}
	if resp[1] == 0x02 {
		if user == "" {
			return fail(fmt.Errorf("socks5 proxy requires auth"))
		}
		ub := []byte(user)
		pb := []byte(pass)
		auth := append([]byte{0x01, byte(len(ub))}, ub...)
		auth = append(auth, byte(len(pb)))
		auth = append(auth, pb...)
		if _, err := conn.Write(auth); err != nil {
			return fail(err)
		}
		ar := make([]byte, 2)
		if _, err := io.ReadFull(conn, ar); err != nil {
			return fail(err)
		}
		if ar[1] != 0x00 {
			return fail(fmt.Errorf("socks5 auth failed"))
		}
	}

	hb := []byte(host)
	req = []byte{0x05, 0x01, 0x00, 0x03, byte(len(hb))}
	req = append(req, hb...)
	p, _ := strconv.Atoi(port)
	req = append(req, byte(p>>8), byte(p&0xff))
	if _, err := conn.Write(req); err != nil {
		return fail(err)
	}
	head := make([]byte, 4)
	if _, err := io.ReadFull(conn, head); err != nil {
		return fail(err)
	}
	if head[1] != 0x00 {
		return fail(fmt.Errorf("socks5 connect failed: code %d", head[1]))
	}
	switch head[3] {
	case 0x01:
		_, err = io.ReadFull(conn, make([]byte, 4+2))
	case 0x03:
		l := make([]byte, 1)
		if _, err = io.ReadFull(conn, l); err == nil {
			_, err = io.ReadFull(conn, make([]byte, int(l[0])+2))
		}
	case 0x04:
		_, err = io.ReadFull(conn, make([]byte, 16+2))
	default:
		err = fmt.Errorf("bad socks5 reply")
	}
	if err != nil {
		return fail(err)
	}
	return conn, nil
}

func dialHTTPConnect(ctx context.Context, proxyAddr, user, pass, host, port string) (net.Conn, error) {
	conn, err := (&net.Dialer{Timeout: 20 * time.Second}).DialContext(ctx, "tcp", proxyAddr)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "CONNECT %s:%s HTTP/1.1\r\nHost: %s:%s\r\n", host, port, host, port)
	if user != "" {
		auth := base64.StdEncoding.EncodeToString([]byte(user + ":" + pass))
		fmt.Fprintf(&b, "Proxy-Authorization: Basic %s\r\n", auth)
	}
	b.WriteString("\r\n")
	if _, err := conn.Write([]byte(b.String())); err != nil {
		_ = conn.Close()
		return nil, err
	}
	br := bufio.NewReader(conn)
	status, err := br.ReadString('\n')
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	if !strings.Contains(status, " 200 ") {
		_ = conn.Close()
		return nil, fmt.Errorf("http proxy CONNECT failed: %s", strings.TrimSpace(status))
	}
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			_ = conn.Close()
			return nil, err
		}
		if line == "\r\n" || line == "\n" {
			break
		}
	}
	return conn, nil
}

func (s *Server) PAC(domains []string) string {
	s.mu.Lock()
	listen := s.cfg.ListenAddr
	s.mu.Unlock()
	return s.PACFor(domains, listen)
}

func (s *Server) PACFor(domains []string, listen string) string {
	proxy := pacProxyAddr(listen)
	var rules []string
	for _, d := range domains {
		d = strings.TrimSpace(d)
		if d == "" {
			continue
		}
		rules = append(rules, fmt.Sprintf(`host == %q || shExpMatch(host, %q)`, d, "*."+d))
	}
	cond := "false"
	if len(rules) > 0 {
		cond = strings.Join(rules, " || ")
	}
	return fmt.Sprintf(`function FindProxyForURL(url, host) {
  if (%s) return "SOCKS5 %s; SOCKS %s; DIRECT";
  return "DIRECT";
}`, cond, proxy, proxy)
}

func pacProxyAddr(listen string) string {
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return "127.0.0.1:1080"
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, port)
}
