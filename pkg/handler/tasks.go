package handler

import (
	"diplom/pkg/db"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func TasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(50)
	if err != nil {

		writeJson(w, map[string]string{
			"error": err.Error(),
		}, http.StatusBadRequest)
		return

	}
	writeJson(w, TasksResp{
		Tasks: tasks,
	}, http.StatusOK)

}

func GetTaskHandler(w http.ResponseWriter, r *http.Request) {

	id := getID(r)

	task, err := db.GetTask(id)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	writeJson(w, task, http.StatusOK)
}

func PutTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeJson(w, map[string]string{
			"error": "invalid json",
		}, http.StatusBadRequest)
		return
	}

	if task.ID == "" {
		task.ID = getID(r)
	}
	if task.ID == "" {
		writeJson(w, map[string]string{"error": "empty id"}, http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		writeJson(w, map[string]string{"error": "empty title"}, http.StatusBadRequest)
		return
	}

	_, err = time.Parse("20060102", task.Date)
	if err != nil {
		writeJson(w, map[string]string{"error": "invalid date"}, http.StatusBadRequest)
		return
	}
	if task.Repeat != "" {
		parts := strings.Split(task.Repeat, " ")
		if len(parts) != 2 {
			writeJson(w, map[string]string{"error": "invalid repeat"}, http.StatusBadRequest)
			return
		}
	}

	err = db.UpdateTask(&task)
	if err != nil {
		writeJson(w, map[string]string{
			"error": err.Error(),
		}, http.StatusBadRequest)
		return
	}

	writeJson(w, task, http.StatusOK)
}

func DoneTaskHandler(w http.ResponseWriter, r *http.Request) {

	id := getID(r)

	task, err := db.GetTask(id)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			writeJson(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
			return
		}

		writeJson(w, map[string]any{}, http.StatusOK)
		return
	}

	next, err := NextDate(time.Now(), task.Date, task.Repeat)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	err = db.UpdateDate(next, id)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	writeJson(w, map[string]any{}, http.StatusOK)
}

func DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := getID(r)

	if id == "" {
		writeJson(w, map[string]string{
			"error": "empty id",
		}, http.StatusBadRequest)
		return
	}

	err := db.DeleteTask(id)
	if err != nil {
		writeJson(w, map[string]string{
			"error": err.Error(),
		}, http.StatusBadRequest)
		return
	}

	writeJson(w, map[string]any{}, http.StatusOK)
}

func getID(r *http.Request) string {
	id := r.URL.Query().Get("id")
	if id != "" {
		return id
	}
	return chi.URLParam(r, "id")
}
