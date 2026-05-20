package server

import (
	"log"
	"net/http"
	"time"

	"github.com/ashcld/FinalProject.git/internal/config"
	"github.com/ashcld/FinalProject.git/internal/handlers"
	"github.com/ashcld/FinalProject.git/internal/storage"
	"github.com/go-chi/chi/v5"
)

type Server struct {
	logger  *log.Logger
	cfg     *config.Config
	server  *http.Server
	storage *storage.Store
}

func CreateServer(logger *log.Logger, cfg *config.Config, s *storage.Store) *Server {
	r := chi.NewRouter()

	r.Handle("/*", http.FileServer(http.Dir("./web")))
	handlers.Init(r, s, cfg)

	httpServer := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{
		logger:  logger,
		cfg:     cfg,
		server:  httpServer,
		storage: s,
	}
}

func (s *Server) Start() error {
	return s.server.ListenAndServe()
}
