package api

import (
	"log"
	"net/http"
	"time"

	"go_final_project/pkg/db"
)

// doneTaskHandler обрабатывает POST /api/task/done?id=<идентификатор> —
// отмечает задачу выполненной. Одноразовая задача удаляется,
// у периодической дата переносится на следующую по правилу. При успехе возвращает {}.
func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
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

	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeDBError(w, err, "удалить задачу")
			return
		}
		writeJSON(w, http.StatusOK, struct{}{})
		return
	}

	next, err := NextDate(time.Now(), task.Date, task.Repeat)
	if err != nil {
		// Правило проверяется при сохранении, поэтому здесь ошибка
		// означает некорректные данные в БД.
		log.Printf("вычисление следующей даты задачи %s: %v", id, err)
		writeError(w, http.StatusInternalServerError, "не удалось вычислить следующую дату задачи")
		return
	}

	if err := db.UpdateDate(next, id); err != nil {
		writeDBError(w, err, "обновить дату задачи")
		return
	}

	writeJSON(w, http.StatusOK, struct{}{})
}
