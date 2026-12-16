// Package api содержит обработчики API-запросов.
package api

import (
	"encoding/json"
	"log"
	"net/http"
)

// dateFormat — формат даты, в котором даты хранятся в БД и передаются в API.
const dateFormat = "20060102"

// Init регистрирует обработчики API.
func Init(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/nextdate", nextDateHandler)
	mux.HandleFunc("POST /api/task", addTaskHandler)
	mux.HandleFunc("GET /api/task", getTaskHandler)
	mux.HandleFunc("PUT /api/task", updateTaskHandler)
	mux.HandleFunc("DELETE /api/task", deleteTaskHandler)
	mux.HandleFunc("POST /api/task/done", doneTaskHandler)
	mux.HandleFunc("GET /api/tasks", tasksHandler)
}

// writeJSON сериализует data в JSON и отправляет его с кодом статуса status.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("ошибка записи JSON-ответа: %v", err)
	}
}

// writeError отправляет ошибку в формате {"error":"<текст>"}.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
