// Package server отвечает за настройку и запуск HTTP-сервера.
package server

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"go_final_project/pkg/api"
)

const (
	// defaultPort — порт по умолчанию, если не задана переменная TODO_PORT.
	defaultPort = 7540
	// webDir — директория с файлами фронтенда.
	webDir = "./web"
)

// Run настраивает маршруты и запускает HTTP-сервер.
func Run() error {
	port, err := getPort()
	if err != nil {
		return err
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir(webDir)))
	api.Init(mux)

	addr := fmt.Sprintf(":%d", port)
	log.Printf("сервер запущен на порту %d", port)
	return http.ListenAndServe(addr, mux)
}

// getPort возвращает порт из переменной окружения TODO_PORT
// или порт по умолчанию, если переменная не задана.
func getPort() (int, error) {
	envPort := os.Getenv("TODO_PORT")
	if envPort == "" {
		return defaultPort, nil
	}
	port, err := strconv.Atoi(envPort)
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("некорректное значение TODO_PORT: %q", envPort)
	}
	return port, nil
}
