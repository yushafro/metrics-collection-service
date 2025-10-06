package metric

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const GetMetricsHandlerPattern = "/"

func GetMetricsHandler(context *gin.Context) {
	metrics, ok := metricStorage.GetMetrics()
	if !ok {
		context.HTML(http.StatusNotFound, "404.html", nil)

		return
	}

	context.HTML(http.StatusOK, "metrics.html", gin.H{
		"metrics": metrics,
	})
}
