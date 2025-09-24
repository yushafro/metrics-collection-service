package router

import (
	"net/http"

	"github.com/yushafro/metrics-collection-service/internal/config/env"
)

func InitServer() {
	mux := http.NewServeMux()

	mux.HandleFunc(UpdateMetricPattern, UpdateMetricHandler)

	err := http.ListenAndServe(":"+env.Port(), mux)
	if err != nil {
		panic(err)
	}
}
