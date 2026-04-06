package main

import (
	"log"
	"net/http"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "[APP]", log.LstdFlags|log.Lshortfile)

	s := server.NewServer(logger)

	if err := s.Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatal("Не удалось запустить сервер: ", err)
	}
}
