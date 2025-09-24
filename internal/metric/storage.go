package metric

var storage = MetricStorage{} //nolint:gochecknoglobals

func AddMetric(metric *Metric) {
	storage.Metrics = append(storage.Metrics, Metric{
		ID:    metric.ID,
		MType: metric.MType,
		Delta: metric.Delta,
		Value: metric.Value,
		Hash:  metric.Hash,
	})
}
