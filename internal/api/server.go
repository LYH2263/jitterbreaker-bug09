package api

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/LYH2263/go-jitterbreaker"
)

type Server struct {
	reg    *jitterbreaker.Registry
	webDir string
	mux    *http.ServeMux
}

func New(reg *jitterbreaker.Registry, webDir string) *Server {
	s := &Server{reg: reg, webDir: webDir, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) routes() {
	s.mux.HandleFunc("/api/health", s.handleHealth)
	s.mux.HandleFunc("/api/stats", s.handleStats)
	s.mux.HandleFunc("/api/targets", s.handleTargets)
	s.mux.HandleFunc("/api/trial", s.handleTrial)
	s.mux.HandleFunc("/api/register", s.handleRegister)
	if s.webDir != "" {
		fs := http.FileServer(http.Dir(s.webDir))
		s.mux.Handle("/style.css", fs)
		s.mux.Handle("/app.js", fs)
		s.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/" {
				http.NotFound(w, r)
				return
			}
			http.ServeFile(w, r, s.webDir+"/index.html")
		})
	}
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) ListenAndServe(addr string) error {
	return (&http.Server{Addr: addr, Handler: s.mux, ReadHeaderTimeout: 5 * time.Second}).ListenAndServe()
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"ok": !s.reg.IsClosed()})
}
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, s.reg.Stats())
}
func (s *Server) handleTargets(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, s.reg.Snapshot())
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", 405)
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if err := s.reg.Register(req.Name, nil); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	writeJSON(w, 200, map[string]string{"ok": "1"})
}

func (s *Server) handleTrial(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", 405)
		return
	}
	var req struct {
		Target string `json:"target"`
		Fail   bool   `json:"fail"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	_, err := s.reg.Execute(r.Context(), req.Target, func(ctx context.Context) error {
		if req.Fail {
			return jitterbreaker.ErrOpen
		}
		return nil
	})
	if err != nil {
		writeJSON(w, 200, map[string]any{"ok": false, "err": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}
