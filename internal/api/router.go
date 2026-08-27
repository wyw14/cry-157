package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-157/internal/service"
)

type Server struct {
	runtime *service.Runtime
	router  chi.Router
}

func NewServer(runtime *service.Runtime) *Server {
	server := &Server{runtime: runtime, router: chi.NewRouter()}
	server.routes()
	return server
}

func (s *Server) routes() {
	s.router.Get("/healthz", s.health)
	s.router.Route("/api", func(router chi.Router) {
		router.Get("/runs", s.listRuns)
		router.Post("/runs", s.createRun)
		router.Get("/runs/{runID}", s.getRun)
		router.Post("/runs/{runID}/cycle", s.cycleRun)
		router.Post("/runs/{runID}/emergency", s.emergencyRun)
		router.Get("/runs/{runID}/events", s.runEvents)
		router.Get("/formulas", s.listFormulas)
		router.Post("/formulas", s.importFormulas)
		router.Get("/equipment", s.equipment)
		router.Get("/quality", s.quality)
		router.Get("/incidents", s.incidents)
	})
}

func (s *Server) Handler() http.Handler {
	return s.router
}
