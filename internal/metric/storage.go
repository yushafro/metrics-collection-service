package metric

var storage = MetricStorage{}

func AddMetric(metric *Metric) {
	storage.Metrics = append(storage.Metrics, Metric{
		ID:    metric.ID,
		MType: metric.MType,
		Delta: metric.Delta,
		Value: metric.Value,
		Hash:  metric.Hash,
	})
}
