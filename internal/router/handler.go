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

var UpdateMetricPattern = fmt.Sprintf("POST /update/{%s}/{%s}/{%s}", MetricType, MetricNamePath, MetricValuePath)

func UpdateMetricHandler(w http.ResponseWriter, r *http.Request) {
	metricType := r.PathValue(MetricType)
	metricName := r.PathValue(MetricNamePath)
	metricValue, err := strconv.ParseFloat(r.PathValue(MetricValuePath), 64)

	if err != nil || !metric.IsValidMetricType(metricType) {
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	metric.AddMetric(&metric.Metric{
		MType: metricType,
		ID:    metricName,
		Value: &metricValue,
	})
	w.WriteHeader(http.StatusOK)
}
