package router

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/yushafro/metrics-collection-service/internal/metric"
)

const (
	MetricType      = "metricType"
	MetricNamePath  = "metricName"
	MetricValuePath = "metricValue"
)

func GetMetricPattern() string {
	return fmt.Sprintf(
		"POST /update/{%s}/{%s}/{%s}",
		MetricType,
		MetricNamePath,
		MetricValuePath,
	)
}

func UpdateMetricHandler(response http.ResponseWriter, request *http.Request) {
	metricType := request.PathValue(MetricType)
	metricName := request.PathValue(MetricNamePath)
	metricValue, err := strconv.ParseFloat(request.PathValue(MetricValuePath), 64)

	if err != nil || !metric.IsValidMetricType(metricType) {
		response.WriteHeader(http.StatusBadRequest)

		return
	}

	metric.AddMetric(&metric.Metric{
		MType: metricType,
		ID:    metricName,
		Value: &metricValue,
	})
	response.WriteHeader(http.StatusOK)
}
