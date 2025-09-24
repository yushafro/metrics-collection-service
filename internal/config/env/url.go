package env

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func URL() string {
	godotenv.Load()
	url := os.Getenv("URL")

	if url == "" {
		protocol := Scheme()
		host := Host()
		port := Port()

		return fmt.Sprintf("%s://%s:%s", protocol, host, port)
	}

	return url
}
