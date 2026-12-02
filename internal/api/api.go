package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/WhyTunesWorkspace/net-anarchy/internal/config"
	"github.com/WhyTunesWorkspace/net-anarchy/internal/engine"
	"github.com/WhyTunesWorkspace/net-anarchy/internal/web"
)

type Server struct {
	engine  *engine.Engine
	cfg     *config.Config
	cfgPath string
}

func New(eng *engine.Engine, cfg *config.Config, cfgPath string) *Server {
	return &Server{engine: eng, cfg: cfg, cfgPath: cfgPath}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.health)
	mux.HandleFunc("/api/status", s.status)
	mux.HandleFunc("/api/catalog", s.catalog)
	mux.HandleFunc("/api/targets", s.targets)
	mux.HandleFunc("/api/targets/", s.target)
	mux.HandleFunc("/api/start", s.start)
	mux.HandleFunc("/api/stop", s.stop)
	mux.HandleFunc("/api/killall", s.killall)
	mux.HandleFunc("/api/test", s.test)
	mux.HandleFunc("/api/logs", s.logs)
	mux.HandleFunc("/api/config", s.config)
	mux.HandleFunc("/api/autoswitch", s.autoswitch)
	mux.HandleFunc("/api/tunnel", s.tunnel)
	mux.HandleFunc("/proxy.pac", s.pac)
	mux.Handle("/", web.Handler())
	return mux
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "time": time.Now()})
}

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	st := s.engine.Status()
	st.ConfigPath = s.cfgPath
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) catalog(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"strategies": s.engine.Catalog()})
}

func (s *Server) targets(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"targets": s.engine.Status().Targets})
	case http.MethodPost:
		var req struct {
			Name    string   `json:"name"`
			URL     string   `json:"url"`
			Domains []string `json:"domains"`
			Mode    string   `json:"mode"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if req.URL == "" && len(req.Domains) == 0 {
			writeError(w, http.StatusBadRequest, "url or domains required")
			return
		}
		if req.Mode == "" {
			req.Mode = "dpi"
		}
		t := config.Target{
			Name:    req.Name,
			URL:     req.URL,
			Domains: req.Domains,
			Enabled: true,
			Mode:    req.Mode,
		}
		added := s.engine.AddTarget(t)
		if err := s.cfg.SaveRelative(s.cfgPath); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		_ = s.engine.StartTarget(added.ID, "")
		writeJSON(w, http.StatusOK, added)
	default:
		writeError(w, http.StatusMethodNotAllowed, "GET or POST required")
	}
}

func (s *Server) target(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/targets/")
	if id == "" {
		writeError(w, http.StatusBadRequest, "target id required")
		return
	}
	switch r.Method {
	case http.MethodDelete:
		if !s.engine.RemoveTarget(id) {
			writeError(w, http.StatusNotFound, "target not found")
			return
		}
		if err := s.cfg.SaveRelative(s.cfgPath); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	default:
		writeError(w, http.StatusMethodNotAllowed, "DELETE required")
	}
}

func (s *Server) start(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		TargetID   string `json:"target_id"`
		StrategyID string `json:"strategy_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.TargetID == "" {
		writeError(w, http.StatusBadRequest, "body must be {\"target_id\":\"...\",\"strategy_id\":\"...\"}")
		return
	}
	if err := s.engine.StartTarget(req.TargetID, req.StrategyID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) stop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		TargetID string `json:"target_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.TargetID == "" {
		s.engine.StopAllTargets()
	} else if err := s.engine.StopTarget(req.TargetID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) killall(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	s.engine.KillAll()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) test(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		TargetID string `json:"target_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		if req.TargetID != "" {
			s.engine.RunTestTarget(ctx, req.TargetID)
		} else {
			s.engine.RunTestAll(ctx)
		}
	}()
	writeJSON(w, http.StatusAccepted, map[string]any{"ok": true, "message": "testing started"})
}

func (s *Server) logs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"lines": s.engine.Logs(r.URL.Query().Get("target_id"))})
}

func (s *Server) config(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.cfg)
	case http.MethodPut:
		var next config.Config
		if err := json.NewDecoder(r.Body).Decode(&next); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		next.Normalize()
		if err := next.Save(s.cfgPath); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "restart_required": true})
	default:
		writeError(w, http.StatusMethodNotAllowed, "GET or PUT required")
	}
}

func (s *Server) autoswitch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.engine.SetAutoSwitch(req.Enabled)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "enabled": req.Enabled})
}

func (s *Server) tunnel(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{
			"status": s.engine.TunnelStatus(),
			"config": s.cfg.Tunnel,
			"pac":    "/proxy.pac",
		})
	case http.MethodPost:
		var req struct {
			Enabled    *bool  `json:"enabled"`
			ListenAddr string `json:"listen_addr"`
			Upstream   string `json:"upstream"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		next := s.cfg.Tunnel
		if req.Enabled != nil {
			next.Enabled = *req.Enabled
		}
		if req.ListenAddr != "" {
			next.ListenAddr = req.ListenAddr
		}
		if req.Upstream != "" {
			next.Upstream = req.Upstream
		}
		if next.ListenAddr == "" {
			next.ListenAddr = "127.0.0.1:1080"
		}
		s.engine.SetTunnelConfig(next)
		if err := s.cfg.SaveRelative(s.cfgPath); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if next.Enabled {
			s.engine.StopTunnel()
			if err := s.engine.StartTunnel(); err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
		} else {
			s.engine.StopTunnel()
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "status": s.engine.TunnelStatus()})
	default:
		writeError(w, http.StatusMethodNotAllowed, "GET or POST required")
	}
}

func (s *Server) pac(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-ns-proxy-autoconfig; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(s.engine.PAC()))
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{"error": msg})
}
