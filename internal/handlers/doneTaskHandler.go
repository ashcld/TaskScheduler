package handlers

import (
	"net/http"

	"github.com/ashcld/FinalProject.git/internal/service"
	"github.com/ashcld/FinalProject.git/internal/storage"
)

func doneTaskHandler(s *storage.Store) http.HandlerFunc {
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

		if task.Repeat == "" {
			err = s.DeleteTask(id)
			if err != nil {
				sendError(w, "failed to delete task", http.StatusInternalServerError)
				return
			}
			sendJSON(w, http.StatusOK, struct{}{})
			return
		}

		now := today()
		nextDate, err := service.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			sendError(w, "failed to calculate next date: "+err.Error(), http.StatusInternalServerError)
			return
		}

		task.Date = nextDate
		err = s.UpdateDate(task)
		if err != nil {
			sendError(w, "failed to update task date: "+err.Error(), http.StatusInternalServerError)
			return
		}

		sendJSON(w, http.StatusOK, struct{}{})
	}
}
