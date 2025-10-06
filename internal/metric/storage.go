package metric

type MetricStorage struct {
	Metrics map[string]Metric
}

func (storage *MetricStorage) AddMetric(metric Metric) {
	storage.Metrics[metric.ID] = metric
}

func (storage *MetricStorage) GetMetric(id string) (*Metric, bool) {
	metric, ok := storage.Metrics[id]

	if !ok {
		return nil, false
	}

	return &metric, true
}

func (storage *MetricStorage) GetMetrics() (map[string]Metric, bool) {
	if len(storage.Metrics) == 0 {
		return nil, false
	}

	return storage.Metrics, true
}

var metricStorage = MetricStorage{ //nolint:gochecknoglobals
	Metrics: make(map[string]Metric),
}
