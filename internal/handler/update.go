package handler

import (
	"net/http"
	"strconv"

	"github.com/yushafro/metrics-collection-service/internal/model"
	"github.com/yushafro/metrics-collection-service/internal/service"
)

const (
	MetricType      = "metricType"
	MetricNamePath  = "metricName"
	MetricValuePath = "metricValue"
)

func UpdateMetricHandler(w http.ResponseWriter, r *http.Request) {
	metricType := r.PathValue(MetricType)

	metricName := r.PathValue(MetricNamePath)
	metricValue, err := strconv.ParseFloat(r.PathValue(MetricValuePath), 64)

	if err != nil || !model.IsCorrectMetricType(metricType) {
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	service.AddMetric(&model.Metric{
		MType: metricType,
		ID:    metricName,
		Value: &metricValue,
	})
	w.WriteHeader(http.StatusOK)
}
