package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/ashcld/FinalProject.git/internal/models"
	"github.com/ashcld/FinalProject.git/internal/storage"
)

func updateTaskHandler(s *storage.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var task models.Task

		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&task); err != nil {
			sendError(w, "failed to decode request body: "+err.Error(), http.StatusBadRequest)
			return
		}

		if task.ID == "" {
			sendError(w, "task id is required", http.StatusBadRequest)
			return
		}
		if task.Title == "" {
			sendError(w, "title is required", http.StatusBadRequest)
			return
		}

		err := checkDate(&task)
		if err != nil {
			sendError(w, err.Error(), http.StatusBadRequest)
			return
		}
		err = s.UpdateTask(&task)
		if err != nil {
			if err.Error() == "task not found" {
				sendError(w, "task not found", http.StatusNotFound)
				return
			}
			sendError(w, "failed to update task", http.StatusInternalServerError)
			return
		}

		sendJSON(w, http.StatusOK, struct{}{})
	}
}
