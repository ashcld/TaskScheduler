package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/ashcld/FinalProject.git/internal/models"
	"github.com/ashcld/FinalProject.git/internal/service"
)

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	var day time.Time
	var err error

	now := r.FormValue("now")
	if now == "" {
		day = today()
	} else {
		day, err = time.Parse(models.DateFormat, now)
		if err != nil {
			sendError(w, "invalid date format", http.StatusBadRequest)
			return
		}
	}

	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	nextDay, err := service.NextDate(day, date, repeat)
	if err != nil {
		sendError(w, fmt.Sprintf("next date calculation error: %v", err), http.StatusBadRequest)
		return
	}

	sendText(w, http.StatusOK, nextDay)
}
