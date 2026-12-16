package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go_final_project/pkg/db"
)

// addTaskHandler обрабатывает POST /api/task — добавляет задачу в БД.
// Возвращает {"id":"<идентификатор>"} или {"error":"<текст ошибки>"}.
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("ошибка десериализации JSON: %v", err))
		return
	}

	if err := checkTask(&task); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		log.Printf("добавление задачи: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось добавить задачу")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"id": strconv.FormatInt(id, 10)})
}

// checkTask проверяет поля задачи и при необходимости корректирует дату.
func checkTask(task *db.Task) error {
	if strings.TrimSpace(task.Title) == "" {
		return errors.New("не указан заголовок задачи")
	}
	return checkDate(task)
}

// checkDate проверяет дату и правило повторения задачи.
// Пустая дата заменяется на сегодняшнюю. Если дата в прошлом,
// подставляется сегодняшняя дата (без правила) или следующая по правилу.
func checkDate(task *db.Task) error {
	now := time.Now()
	if task.Date == "" {
		task.Date = now.Format(dateFormat)
	}

	t, err := time.Parse(dateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("дата %q должна быть в формате ГГГГММДД", task.Date)
	}

	var next string
	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("некорректное правило повторения: %w", err)
		}
	}

	if afterNow(now, t) {
		if task.Repeat == "" {
			task.Date = now.Format(dateFormat)
		} else {
			task.Date = next
		}
	}
	return nil
}
