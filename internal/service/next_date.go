package service

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ashcld/FinalProject.git/internal/models"
)

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("no recurrence rule input")
	}
	date, err := time.Parse(models.DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("format parsing error: %w", err)
	}

	var week [8]bool
	var month [13]bool

	form := strings.SplitN(repeat, " ", 2)

	switch form[0] {
	case "y":
		if len(form) > 1 {
			return "", errors.New("invalid year value")
		}

		date = date.AddDate(1, 0, 0)
		for !date.After(now) {
			date = date.AddDate(1, 0, 0)
		}

	case "d":
		if len(form) < 2 {
			return "", errors.New("requires an interval")
		}
		num, err := strconv.Atoi(strings.TrimSpace(form[1]))
		if err != nil {
			return "", fmt.Errorf("interval conversion error: %w", err)
		}
		if num <= 0 || num > 400 {
			return "", errors.New("invalid day interval")
		}
		date = date.AddDate(0, 0, num)
		for !date.After(now) {
			date = date.AddDate(0, 0, num)
		}

	case "w":
		if len(form) < 2 {
			return "", errors.New("requires weekday list")
		}
		numSl := strings.Split(form[1], ",")
		for _, n := range numSl {
			num, err := strconv.Atoi(strings.TrimSpace(n))
			if err != nil || num < 1 || num > 7 {
				return "", fmt.Errorf("invalid weekday value: %s", n)
			}
			week[num] = true
		}

		for {
			date = date.AddDate(0, 0, 1)
			next := int(date.Weekday())
			if next == 0 {
				next = 7
			}
			if week[next] && date.After(now) {
				break
			}
		}

	case "m":
		if len(form) < 2 {
			return "", errors.New("requires day list")
		}
		arg := strings.SplitN(form[1], " ", 2)

		var days []int
		for _, s := range strings.Split(arg[0], ",") {
			n, err := strconv.Atoi(strings.TrimSpace(s))
			if err != nil || (n == 0) || (n > 31) || (n < -2) {
				return "", fmt.Errorf("invalid month day value: %s", s)
			}
			days = append(days, n)
		}

		if len(arg) == 2 && strings.TrimSpace(arg[1]) != "" {
			for _, s := range strings.Split(arg[1], ",") {
				n, err := strconv.Atoi(strings.TrimSpace(s))
				if err != nil || (n < 1) || (n > 12) {
					return "", fmt.Errorf("invalid month value: %s", s)
				}
				month[n] = true
			}
		} else {
			for i := 1; i <= 12; i++ {
				month[i] = true
			}
		}

		for {
			date = date.AddDate(0, 0, 1)
			if !month[int(date.Month())] {
				continue
			}
			if findMonthDay(date, days) && date.After(now) {
				break
			}
		}

	default:
		return "", errors.New("invalid character")
	}

	return date.Format(models.DateFormat), nil
}

func findMonthDay(date time.Time, days []int) bool {
	lastDay := lastMonthDay(date)

	for _, d := range days {
		switch d {
		case -1:
			if date.Day() == lastDay {
				return true
			}
		case -2:
			if date.Day() == lastDay-1 {
				return true
			}
		default:
			if date.Day() == d {
				return true
			}
		}
	}
	return false
}

func lastMonthDay(t time.Time) int {
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, t.Location()).Day()
}
