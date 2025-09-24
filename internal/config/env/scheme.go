package env

import (
	"os"

	"github.com/joho/godotenv"
)

func Scheme() string {
	godotenv.Load()

	scheme := os.Getenv("SCHEME")
	if scheme == "" {
		scheme = "http"
	}

	return scheme
}
