package api

import (
	"log"
	"net/http"
	"strings"
	"time"

	"go_final_project/pkg/db"
)

const (
	// tasksLimit — максимальное количество задач в ответе /api/tasks.
	tasksLimit = 50
	// searchDateFormat — формат даты в строке поиска.
	searchDateFormat = "02.01.2006"
)

// TasksResp — ответ обработчика /api/tasks.
type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// tasksHandler обрабатывает GET /api/tasks[?search=<строка или дата 02.01.2006>].
// Возвращает ближайшие задачи, задачи на указанную дату
// или задачи, у которых строка поиска есть в заголовке или комментарии.
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	var (
		tasks []*db.Task
		err   error
	)

	search := strings.TrimSpace(r.FormValue("search"))
	if search == "" {
		tasks, err = db.Tasks(tasksLimit)
	} else if date, parseErr := time.Parse(searchDateFormat, search); parseErr == nil {
		tasks, err = db.TasksByDate(date.Format(dateFormat), tasksLimit)
	} else {
		tasks, err = db.SearchTasks(search, tasksLimit)
	}
	if err != nil {
		log.Printf("получение списка задач: %v", err)
		writeError(w, http.StatusInternalServerError, "не удалось получить список задач")
		return
	}

	writeJSON(w, http.StatusOK, TasksResp{Tasks: tasks})
}
