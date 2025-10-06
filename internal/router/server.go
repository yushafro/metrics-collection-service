package router

import (
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yushafro/metrics-collection-service/internal/env"
	"github.com/yushafro/metrics-collection-service/internal/metric"
)

const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 20 * time.Second
	idleTimeout       = 120 * time.Second
)

func InitServer() {
	gin.SetMode(os.Getenv(gin.EnvGinMode))

	router := gin.Default()
	router.LoadHTMLGlob("web/templates/*")

	router.GET(metric.GetMetricsHandlerPattern, metric.GetMetricsHandler)
	router.GET(metric.GetGetMetricPattern(), metric.GetMetricHandler)
	router.POST(metric.GetUpdateMetricPattern(), metric.UpdateMetricHandler)

	server := http.Server{
		Addr:              ":" + env.Port(),
		Handler:           router,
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
