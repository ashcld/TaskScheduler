package handlers

import (
	"github.com/ashcld/FinalProject.git/internal/config"
	"github.com/ashcld/FinalProject.git/internal/storage"
	"github.com/go-chi/chi/v5"
)

func Init(r *chi.Mux, s *storage.Store, cfg *config.Config) {
	r.Get("/api/nextdate", nextDayHandler)
	r.Post("/api/signin", signIn(cfg))

	r.Group(func(r chi.Router) {
		r.Use(authMiddleware(cfg.Password))

		r.Post("/api/task", addTaskHandler(s))
		r.Get("/api/task", getTaskHandler(s))
		r.Put("/api/task", updateTaskHandler(s))
		r.Get("/api/tasks", getTasksHandler(s))
		r.Post("/api/task/done", doneTaskHandler(s))
		r.Delete("/api/task", deleteTaskHandler(s))
	})
}
