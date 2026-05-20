package handlers

import (
	"net/http"

	"github.com/ashcld/FinalProject.git/internal/storage"
)

func getTaskHandler(s *storage.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")

		if id == "" {
			sendError(w, "task id is required", http.StatusBadRequest)
			return
		}

		task, err := s.GetTask(id)
		if err != nil {
			sendError(w, "task not found", http.StatusNotFound)
			return
		}

		sendJSON(w, http.StatusOK, task)
	}
}
