package main

import (
	"log"

	"go_final_project/pkg/server"
)

func main() {
	if err := server.Run(); err != nil {
		log.Fatalf("ошибка запуска сервера: %v", err)
	}
}
