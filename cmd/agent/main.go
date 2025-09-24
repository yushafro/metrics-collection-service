package main

import (
	"log/slog"

	"github.com/joho/godotenv"
	"github.com/yushafro/metrics-collection-service/internal/agent"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		slog.Error("cmd/agent/main: failed to load env")
	}

	agent.InitClient()
	select {}
}
