package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/ashcld/FinalProject.git/internal/models"
	"github.com/ashcld/FinalProject.git/internal/service"
	"github.com/ashcld/FinalProject.git/internal/storage"
)

func addTaskHandler(s *storage.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var task models.Task

		decoder := json.NewDecoder(r.Body)
		if err := decoder.Decode(&task); err != nil {
			sendError(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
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
		id, err := s.AddTask(&task)
		if err != nil {
			sendError(w, "failed to add task", http.StatusBadRequest)
			return
		}

		sendJSON(w, http.StatusOK, map[string]string{"id": fmt.Sprintf("%d", id)})
	}
}

func checkDate(task *models.Task) error {
	now := today()
	var next string

	if task.Date == "" {
		task.Date = now.Format(models.DateFormat)
	}
	t, err := time.Parse(models.DateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("invalid date format: %w", err)
	}

	if len(task.Repeat) != 0 {
		next, err = service.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("next date calculation error: %w", err)
		}
	}
	if now.After(t) {
		if len(task.Repeat) == 0 {
			task.Date = now.Format(models.DateFormat)
		} else {
			task.Date = next
		}
	}

	return nil
}
