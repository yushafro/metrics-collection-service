package env

import (
	"os"

	"github.com/joho/godotenv"
)

func Addr() string {
	godotenv.Load()

	host := os.Getenv("HOST")
	port := os.Getenv("PORT")

	return host + ":" + port
}
