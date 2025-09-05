package router

import (
	"fmt"
	"net/http"

	"github.com/yushafro/metrics-collection-service/internal/config/env"
	"github.com/yushafro/metrics-collection-service/internal/handler"
)

func InitServer() {
	mux := http.NewServeMux()

	updateMetricURL := fmt.Sprintf("POST /update/{%s}/{%s}/{%s}", handler.MetricType, handler.MetricNamePath, handler.MetricValuePath)
	mux.HandleFunc(updateMetricURL, handler.UpdateMetricHandler)

	err := http.ListenAndServe(env.Addr(), mux)
	if err != nil {
		panic(err)
	}
}
