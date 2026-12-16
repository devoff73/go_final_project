package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"go_final_project/pkg/db"
)

var (
	errNoID      = errors.New("не указан идентификатор задачи")
	errInvalidID = errors.New("некорректный идентификатор задачи")
)

// checkID проверяет, что идентификатор задачи указан и является положительным числом.
func checkID(id string) error {
	if id == "" {
		return errNoID
	}
	if n, err := strconv.ParseInt(id, 10, 64); err != nil || n <= 0 {
		return errInvalidID
	}
	return nil
}

// writeDBError отправляет ответ на ошибку работы с БД:
// 404 — если задача не найдена, иначе 500 с записью ошибки в лог.
func writeDBError(w http.ResponseWriter, err error, action string) {
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	log.Printf("%s: %v", action, err)
	writeError(w, http.StatusInternalServerError, "не удалось "+action)
}

// getTaskHandler обрабатывает GET /api/task?id=<идентификатор> — возвращает задачу.
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if err := checkID(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeDBError(w, err, "получить задачу")
		return
	}

	writeJSON(w, http.StatusOK, task)
}

// updateTaskHandler обрабатывает PUT /api/task — изменяет параметры задачи.
// Данные проверяются так же, как при добавлении. При успехе возвращает {}.
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("ошибка десериализации JSON: %v", err))
		return
	}

	if err := checkID(task.ID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := checkTask(&task); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := db.UpdateTask(&task); err != nil {
		writeDBError(w, err, "изменить задачу")
		return
	}

	writeJSON(w, http.StatusOK, struct{}{})
}

// deleteTaskHandler обрабатывает DELETE /api/task?id=<идентификатор> — удаляет задачу.
// При успехе возвращает {}.
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if err := checkID(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := db.DeleteTask(id); err != nil {
		writeDBError(w, err, "удалить задачу")
		return
	}

	writeJSON(w, http.StatusOK, struct{}{})
}
