package metric

import "runtime"

type Metric struct {
	ID    string   `json:"id"`
	MType string   `json:"type"`
	Delta *int64   `json:"delta,omitempty"`
	Value *float64 `json:"value,omitempty"`
	Hash  string   `json:"hash,omitempty"`
}

type MetricStorage struct {
	Metrics []Metric
}

type MetricStats struct {
	RuntimeMetrics runtime.MemStats
	RandomValue    Gauge
	PollCount      Counter
}

func MapMetrics(m *MetricStats) map[string]any {
	r := m.RuntimeMetrics

	return map[string]any{
		"Alloc":         Gauge(r.Alloc),
		"BuckHashSys":   Gauge(r.BuckHashSys),
		"Frees":         Gauge(r.Frees),
		"GCCPUFraction": Gauge(r.GCCPUFraction),
		"HeapAlloc":     Gauge(r.HeapAlloc),
		"HeapIdle":      Gauge(r.HeapIdle),
		"HeapInuse":     Gauge(r.HeapInuse),
		"HeapObjects":   Gauge(r.HeapObjects),
		"HeapReleased":  Gauge(r.HeapReleased),
		"HeapSys":       Gauge(r.HeapSys),
		"LastGC":        Gauge(r.LastGC),
		"Lookups":       Gauge(r.Lookups),
		"MCacheInuse":   Gauge(r.MCacheInuse),
		"MCacheSys":     Gauge(r.MCacheSys),
		"MSpanInuse":    Gauge(r.MSpanInuse),
		"MSpanSys":      Gauge(r.MSpanSys),
		"Mallocs":       Gauge(r.Mallocs),
		"NextGC":        Gauge(r.NextGC),
		"NumForcedGC":   Gauge(r.NumForcedGC),
		"NumGC":         Gauge(r.NumGC),
		"OtherSys":      Gauge(r.OtherSys),
		"PauseTotalNs":  Gauge(r.PauseTotalNs),
		"StackInuse":    Gauge(r.StackInuse),
		"StackSys":      Gauge(r.StackSys),
		"Sys":           Gauge(r.Sys),
		"TotalAlloc":    Gauge(r.TotalAlloc),
		"RandomValue":   m.RandomValue,
		"PollCount":     m.PollCount,
	}
}
