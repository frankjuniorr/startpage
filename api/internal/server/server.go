// Package server is the HTTP layer of the API.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"time"

	"github.com/frankjuniorr/startpage/api/internal/links"
	"github.com/frankjuniorr/startpage/api/internal/live"
)

// Live provides the last snapshot and can collect a new one.
type Live interface {
	Snapshot() live.Snapshot
	Refresh(context.Context)
}

// Server holds the dependencies of the handlers.
type Server struct {
	Repo    links.Repository
	Live    Live
	Ping    func(context.Context) error // database readiness
	Version string
}

// Handler routes the API.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok\n")) })
	mux.HandleFunc("GET /readyz", s.ready)
	mux.HandleFunc("GET /api/links", s.getLinks)
	mux.HandleFunc("PUT /api/links", s.putLinks)
	mux.HandleFunc("GET /api/live", func(w http.ResponseWriter, _ *http.Request) { reply(w, http.StatusOK, s.Live.Snapshot()) })
	mux.HandleFunc("GET /api/version", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, map[string]string{"version": s.Version})
	})
	return mux
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.Ping(ctx); err != nil {
		http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Write([]byte("ok\n"))
}

func (s *Server) getLinks(w http.ResponseWriter, r *http.Request) {
	list, err := s.Repo.Get(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, http.StatusOK, list)
}

// putLinks replaces the whole list: add, edit, remove, reorder and undo are all this.
func (s *Server) putLinks(w http.ResponseWriter, r *http.Request) {
	// Requiring JSON forces a CORS preflight, which is never granted: other sites cannot write.
	if t, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); t != "application/json" {
		reply(w, http.StatusUnsupportedMediaType, map[string]string{"error": "envie application/json"})
		return
	}
	var in links.List
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
		reply(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
		return
	}
	clean, err := links.Normalize(in.Links)
	if err != nil {
		fail(w, err)
		return
	}
	saved, err := s.Repo.Replace(r.Context(), in.Revision, clean)
	if err != nil {
		fail(w, err)
		return
	}
	// New links get their status without waiting for the next tick.
	go func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 30*time.Second)
		defer cancel()
		s.Live.Refresh(ctx)
	}()
	reply(w, http.StatusOK, saved)
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, links.ErrInvalid):
		reply(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
	case errors.Is(err, links.ErrConflict):
		reply(w, http.StatusConflict, map[string]string{"error": err.Error()})
	default:
		slog.Error("request failed", "error", err)
		reply(w, http.StatusInternalServerError, map[string]string{"error": "erro interno"})
	}
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}
