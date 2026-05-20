package handlers

import (
	"net/http"

	"github.com/ashcld/FinalProject.git/internal/storage"
)

func deleteTaskHandler(s *storage.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		if id == "" {
			sendError(w, "task id is required", http.StatusBadRequest)
			return
		}

		err := s.DeleteTask(id)
		if err != nil {
			sendError(w, "failed to delete task", http.StatusInternalServerError)
			return
		}

		sendJSON(w, http.StatusOK, struct{}{})
	}
}
