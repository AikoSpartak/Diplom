package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

const DateFormat = "20060102"

func Init(r chi.Router) {
	r.Get("/api/nextdate", NextDayHandler)
}

func NextDayHandler(w http.ResponseWriter, r *http.Request) {

	//Берем парамертры из запроса
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	//парсим данные даты
	now, err := time.Parse(DateFormat, nowStr)
	if err != nil {
		w.Header().Set("content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ResponseHanlder("Ошибка парсинга", err.Error()))
		return
	}

	//находим следующую дату задачи
	result, err := NextDate(now, dateStr, repeat)
	if err != nil {
		w.Header().Set("content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ResponseHanlder("Ошибка валидации", err.Error()))
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(result))
}
