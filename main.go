package main

import (
	"fmt"
	"log"
	"os"

	"go_final_project/pkg/db"
	"go_final_project/pkg/server"
)

// defaultDBFile — путь к файлу БД, если не задана переменная TODO_DBFILE.
const defaultDBFile = "scheduler.db"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run инициализирует БД и запускает сервер.
// Вынесена из main, чтобы defer закрывал БД до завершения программы.
func run() error {
	if err := db.Init(getDBFile()); err != nil {
		return fmt.Errorf("ошибка инициализации БД: %w", err)
	}
	defer db.Close()

	if err := server.Run(); err != nil {
		return fmt.Errorf("ошибка запуска сервера: %w", err)
	}
	return nil
}

// getDBFile возвращает путь к файлу БД из переменной окружения TODO_DBFILE
// или путь по умолчанию, если переменная не задана.
func getDBFile() string {
	if dbFile := os.Getenv("TODO_DBFILE"); dbFile != "" {
		return dbFile
	}
	return defaultDBFile
}
