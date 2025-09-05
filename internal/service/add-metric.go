package service

import (
	"fmt"

	model "github.com/yushafro/metrics-collection-service/internal/model"
)

func AddMetric(metric *model.Metric) {
	storage := model.MemStorage{}

	storage.Metrics = append(storage.Metrics, model.Metric{
		ID:    metric.ID,
		MType: metric.MType,
		Delta: metric.Delta,
		Value: metric.Value,
		Hash:  metric.Hash,
	})

	fmt.Println(storage)
}
