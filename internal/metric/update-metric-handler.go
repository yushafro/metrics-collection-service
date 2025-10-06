package metric

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const (
	MetricTypePath  = "metricType"
	MetricNamePath  = "metricName"
	MetricValuePath = "metricValue"
)

func GetUpdateMetricPattern() string {
	return fmt.Sprintf(
		"/update/:%s/:%s/:%s",
		MetricTypePath,
		MetricNamePath,
		MetricValuePath,
	)
}

func UpdateMetricHandler(context *gin.Context) {
	metricType := context.Param(MetricTypePath)
	metricName := context.Param(MetricNamePath)
	metricValue, err := strconv.ParseFloat(context.Param(MetricValuePath), 64)

	if err != nil || !IsValidMetricType(metricType) {
		context.Writer.WriteHeader(http.StatusBadRequest)

		return
	}

	metricStorage.AddMetric(Metric{
		Type:  metricType,
		ID:    metricName,
		Value: &metricValue,
	})

	context.Writer.WriteHeader(http.StatusOK)
}
