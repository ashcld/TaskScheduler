package handlers

import (
	"net/http"
	"time"

	"github.com/ashcld/FinalProject.git/internal/models"
	"github.com/ashcld/FinalProject.git/internal/storage"
)

type tasksResp struct {
	Tasks []*models.Task `json:"tasks"`
}

func getTasksHandler(s *storage.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		search := r.URL.Query().Get("search")

		var tasks []*models.Task
		var err error

		switch {
		case search == "":
			tasks, err = s.GetTasks(50)

		case correctDate(search):
			date, _ := time.Parse("02.01.2006", search)
			tasks, err = s.GetTasksByDate(date.Format(models.DateFormat), 50)

		default:
			tasks, err = s.SearchTasks(search, 50)
		}

		if err != nil {
			sendError(w, "failed to get task list: "+err.Error(), http.StatusInternalServerError)
			return
		}
		sendJSON(w, http.StatusOK, tasksResp{Tasks: tasks})
	}
}

func correctDate(s string) bool {
	_, err := time.Parse("02.01.2006", s)
	return err == nil
}
