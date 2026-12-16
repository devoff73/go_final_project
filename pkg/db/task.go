package db

import (
	"database/sql"
	"errors"
	"strings"
)

// ErrNotFound возвращается, если задача с указанным id не найдена.
var ErrNotFound = errors.New("задача не найдена")

// Task — задача планировщика.
type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// AddTask добавляет задачу в таблицу scheduler и возвращает её идентификатор.
func AddTask(task *Task) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetTask возвращает задачу по идентификатору.
// Если задачи нет, возвращает ErrNotFound.
func GetTask(id string) (*Task, error) {
	query := `SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`
	var task Task
	err := db.QueryRow(query, id).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// UpdateTask обновляет все поля задачи с идентификатором task.ID.
// Если задачи нет, возвращает ErrNotFound.
func UpdateTask(task *Task) error {
	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

// UpdateDate меняет дату задачи с идентификатором id на next.
// Если задачи нет, возвращает ErrNotFound.
func UpdateDate(next string, id string) error {
	res, err := db.Exec(`UPDATE scheduler SET date = ? WHERE id = ?`, next, id)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

// DeleteTask удаляет задачу с идентификатором id.
// Если задачи нет, возвращает ErrNotFound.
func DeleteTask(id string) error {
	res, err := db.Exec(`DELETE FROM scheduler WHERE id = ?`, id)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

// checkAffected возвращает ErrNotFound, если запрос не затронул ни одной записи.
func checkAffected(res sql.Result) error {
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrNotFound
	}
	return nil
}

// Tasks возвращает не более limit ближайших задач, отсортированных по дате.
func Tasks(limit int) ([]*Task, error) {
	query := `SELECT id, date, title, comment, repeat FROM scheduler
		ORDER BY date, id LIMIT ?`
	return selectTasks(query, limit)
}

// TasksByDate возвращает не более limit задач на дату date (формат 20060102).
func TasksByDate(date string, limit int) ([]*Task, error) {
	query := `SELECT id, date, title, comment, repeat FROM scheduler
		WHERE date = ? ORDER BY id LIMIT ?`
	return selectTasks(query, date, limit)
}

// SearchTasks возвращает не более limit задач, у которых строка search
// встречается в заголовке или комментарии. Задачи отсортированы по дате.
func SearchTasks(search string, limit int) ([]*Task, error) {
	pattern := "%" + escapeLike(search) + "%"
	query := `SELECT id, date, title, comment, repeat FROM scheduler
		WHERE title LIKE ? ESCAPE '\' OR comment LIKE ? ESCAPE '\'
		ORDER BY date, id LIMIT ?`
	return selectTasks(query, pattern, pattern, limit)
}

// escapeLike экранирует спецсимволы LIKE (\, %, _),
// чтобы они искались как обычные символы.
func escapeLike(s string) string {
	return likeReplacer.Replace(s)
}

var likeReplacer = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// selectTasks выполняет SELECT-запрос и возвращает найденные задачи.
// Если задач нет, возвращает пустой (не nil) слайс.
func selectTasks(query string, args ...any) ([]*Task, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]*Task, 0)
	for rows.Next() {
		var task Task
		if err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, err
		}
		tasks = append(tasks, &task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}
