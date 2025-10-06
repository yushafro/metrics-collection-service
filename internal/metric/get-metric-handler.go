package metric

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetGetMetricPattern() string {
	return fmt.Sprintf(
		"/value/:%s/:%s",
		MetricTypePath,
		MetricNamePath,
	)
}

func GetMetricHandler(context *gin.Context) {
	metricType := context.Param(MetricTypePath)
	metricName := context.Param(MetricNamePath)

	if !IsValidMetricType(metricType) {
		context.Writer.WriteHeader(http.StatusBadRequest)

		return
	}

	metric, ok := metricStorage.GetMetric(metricName)
	if !ok {
		context.Writer.WriteHeader(http.StatusNotFound)

		return
	}

	value := fmt.Sprintf("%.2f", *metric.Value)
	context.String(http.StatusOK, value)
}
