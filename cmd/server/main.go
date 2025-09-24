package main

import (
	"log/slog"

	"github.com/joho/godotenv"
	"github.com/yushafro/metrics-collection-service/internal/router"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		slog.Error("cmd/server/main: failed to load env")
	}

	router.InitServer()
}
