package handler

import (
	"diplom/pkg/db"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func AddTaskHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json; charset=UTF-8")

	var task db.Task

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeJson(w, map[string]string{
			"error": "invalid json",
		}, http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		writeJson(w, map[string]string{
			"error": "empty title",
		}, http.StatusBadRequest)
		return
	}

	err = checkDate(&task)
	if err != nil {
		writeJson(w, map[string]string{
			"error": err.Error(),
		}, http.StatusBadRequest)
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJson(w, map[string]string{
			"error": "db error",
		}, http.StatusInternalServerError)
		return
	}

	writeJson(w, map[string]string{
		"id": fmt.Sprint(id),
	}, http.StatusOK)

}

func checkDate(task *db.Task) error {

	now := time.Now()
	today := now.Format("20060102")

	if task.Date == "" {
		task.Date = today
	}

	if _, err := time.Parse("20060102", task.Date); err != nil {
		return fmt.Errorf("invalid date format")
	}

	if task.Date >= today {
		return nil
	}

	if task.Repeat == "" {
		task.Date = today
		return nil
	}

	next, err := NextDate(now, today, task.Repeat)
	if err != nil {
		return err
	}

	task.Date = next
	return nil
}
func writeJson(w http.ResponseWriter, data any, status int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
