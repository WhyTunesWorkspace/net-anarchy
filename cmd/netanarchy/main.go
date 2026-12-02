package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/WhyTunesWorkspace/net-anarchy/internal/api"
	"github.com/WhyTunesWorkspace/net-anarchy/internal/config"
	"github.com/WhyTunesWorkspace/net-anarchy/internal/engine"
)

var version = "dev"

func main() {
	var (
		configPath  = flag.String("config", "config.json", "path to config file")
		listen      = flag.String("listen", "", "override listen address (for example 127.0.0.1:16789)")
		noBrowser   = flag.Bool("no-browser", false, "do not open the web UI automatically")
		showVersion = flag.Bool("version", false, "print version and exit")
	)
	flag.Parse()

	if *showVersion {
		fmt.Printf("netanarchy %s\n", version)
		return
	}

	cfgPath := resolveConfigPath(*configPath)
	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if *listen != "" {
		cfg.ListenAddr = *listen
	}
	cfg.Normalize()
	if ensureWinwsPath(cfg) {
		_ = cfg.SaveRelative(cfgPath)
	}

	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		log.Fatalf("create data dir: %v", err)
	}

	eng := engine.New(cfg)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	eng.Start(ctx)

	srv := &http.Server{
		Handler:           api.New(eng, cfg, cfgPath).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ln, err := net.Listen("tcp", cfg.ListenAddr)
	if err != nil {
		log.Fatalf("listen %s: %v", cfg.ListenAddr, err)
	}

	uiURL := browserURL(cfg.ListenAddr)
	go func() {
		log.Printf("Net Anarchy %s listening on %s", version, uiURL)
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server: %v", err)
		}
	}()

	if !*noBrowser {
		go openBrowser(uiURL)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("shutting down")
	cancel()
	eng.Stop()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
}

func ensureWinwsPath(cfg *config.Config) bool {
	if _, err := os.Stat(cfg.WinwsPath); err == nil {
		return false
	}
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	exeDir := filepath.Dir(exe)
	candidates := []string{
		filepath.Join(exeDir, "bin", "winws.exe"),
		filepath.Join(exeDir, "winws.exe"),
	}
	if cfg.BinDir != "" {
		candidates = append(candidates, filepath.Join(cfg.BinDir, "winws.exe"))
	}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			cfg.WinwsPath = candidate
			cfg.BinDir = filepath.Dir(candidate)
			return true
		}
	}
	return false
}

func resolveConfigPath(p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	exe, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exe)
		exeCandidate := filepath.Join(exeDir, p)
		if _, statErr := os.Stat(exeCandidate); statErr == nil {
			return exeCandidate
		}
		// In `go run` the executable lives in a temporary go-build directory.
		// Prefer the current directory there so development uses the repo config.
		if !strings.Contains(strings.ToLower(exeDir), "go-build") {
			return exeCandidate
		}
	}
	if abs, absErr := filepath.Abs(p); absErr == nil {
		return abs
	}
	return p
}

func browserURL(listen string) string {
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return "http://" + listen
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port)
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		log.Printf("open browser: %v", err)
	}
}
