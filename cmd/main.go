package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// Создаем логгер
	logger := log.New(os.Stdout, "", log.LstdFlags)

	// Создаем сервер с помощью функции из пакета server
	srv := server.New(logger)

	// Запускаем сервер
	logger.Println("Starting server on :8080")
	if err := srv.Start(); err != nil {
		logger.Fatalf("Failed to start server: %v", err)
	}
}
