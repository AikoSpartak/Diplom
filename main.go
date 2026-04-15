package main

import (
	"diplom/pkg/db"
	"diplom/pkg/handler"
	"diplom/pkg/server"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {

	err := db.Init("./scheduler.db")
	if err != nil {
		fmt.Println("Ошибка БД:", err)
		return
	}

	r := chi.NewRouter()

	r.Get("/api/nextdate", handler.NextDayHandler)

	r.Post("/api/task", handler.AddTaskHandler)
	r.Get("/api/tasks", handler.TasksHandler)

	r.Get("/api/task", handler.GetTaskHandler)
	r.Get("/api/task/{id}", handler.GetTaskHandler)

	r.Put("/api/task", handler.PutTaskHandler)
	r.Put("/api/task/{id}", handler.PutTaskHandler)

	r.Post("/api/task/done", handler.DoneTaskHandler)
	r.Delete("/api/task", handler.DeleteTaskHandler)

	webDir := "./web"
	fileServer := http.FileServer(http.Dir(webDir))

	r.Handle("/*", http.StripPrefix("/", fileServer))

	fmt.Println("Запускаем сервер")

	srv := &server.Server{}
	if err := srv.ServerRun("7540", r); err != nil {
		panic(err)
	}

}
