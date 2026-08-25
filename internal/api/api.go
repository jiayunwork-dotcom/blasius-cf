package api

import (
	"net/http"

	"blasius-cf/internal/threshold"
)

type Server struct {
	mux       *http.ServeMux
	addr      string
	webDir    string
	threshReL float64
}

type Config struct {
	Addr         string
	WebDir       string
	ThresholdReL float64
}

func DefaultConfig() Config {
	return Config{Addr: ":8080", WebDir: "", ThresholdReL: threshold.DefaultReL}
}

func New(cfg Config) *Server {
	if cfg.ThresholdReL <= 0 {
		cfg.ThresholdReL = threshold.DefaultReL
	}
	s := &Server{mux: http.NewServeMux(), addr: cfg.Addr, webDir: cfg.WebDir, threshReL: cfg.ThresholdReL}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) Addr() string { return s.addr }

func (s *Server) Threshold() float64 { return s.threshReL }

func (s *Server) ListenAndServe() error {
	return http.ListenAndServe(s.addr, s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("/api/local", s.handleLocal)
	s.mux.HandleFunc("/api/plate", s.handlePlate)
	s.mux.HandleFunc("/api/health", s.handleHealth)
	s.mux.HandleFunc("/api/endpoints", s.handleEndpoints)
	if s.webDir != "" {
		fs := http.FileServer(http.Dir(s.webDir))
		s.mux.Handle("/", fs)
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (s *Server) handleEndpoints(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]interface{}{
		"endpoints": []string{"/api/local", "/api/plate", "/api/health", "/api/endpoints"},
	})
}
