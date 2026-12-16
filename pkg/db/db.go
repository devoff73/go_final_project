// Package db отвечает за работу с базой данных SQLite.
package db

import (
	"database/sql"
	"errors"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

// schema — SQL-команды для создания таблицы scheduler и индекса по дате.
const schema = `
CREATE TABLE scheduler (
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    date    CHAR(8) NOT NULL DEFAULT '',
    title   VARCHAR(255) NOT NULL DEFAULT '',
    comment TEXT NOT NULL DEFAULT '',
    repeat  VARCHAR(128) NOT NULL DEFAULT ''
);
CREATE INDEX scheduler_date ON scheduler (date);
`

// db — открытое подключение к базе данных.
var db *sql.DB

// Init открывает базу данных из файла dbFile.
// Если файла не существует, создаёт таблицу scheduler и индекс.
func Init(dbFile string) error {
	_, err := os.Stat(dbFile)
	install := errors.Is(err, os.ErrNotExist)
	if err != nil && !install {
		return fmt.Errorf("проверка файла БД %q: %w", dbFile, err)
	}

	conn, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("открытие БД %q: %w", dbFile, err)
	}
	if err = conn.Ping(); err != nil {
		conn.Close()
		return fmt.Errorf("подключение к БД %q: %w", dbFile, err)
	}

	if install {
		if _, err = conn.Exec(schema); err != nil {
			conn.Close()
			return fmt.Errorf("создание схемы БД: %w", err)
		}
	}

	db = conn
	return nil
}

// Close закрывает подключение к базе данных.
func Close() error {
	if db == nil {
		return nil
	}
	return db.Close()
}
