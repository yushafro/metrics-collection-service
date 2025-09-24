package router

import (
	"net/http"
	"time"

	"github.com/yushafro/metrics-collection-service/internal/config/env"
)

const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 20 * time.Second
	idleTimeout       = 120 * time.Second
)

func InitServer() {
	mux := http.NewServeMux()
	mux.HandleFunc(GetMetricPattern(), UpdateMetricHandler)

	server := http.Server{
		Addr:              ":" + env.Port(),
		Handler:           mux,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
