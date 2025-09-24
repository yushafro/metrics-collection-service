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

func MapMetrics(mStats *MetricStats) map[string]any {
	rMem := mStats.RuntimeMetrics

	return map[string]any{
		"Alloc":         Gauge(rMem.Alloc),
		"BuckHashSys":   Gauge(rMem.BuckHashSys),
		"Frees":         Gauge(rMem.Frees),
		"GCCPUFraction": Gauge(rMem.GCCPUFraction),
		"HeapAlloc":     Gauge(rMem.HeapAlloc),
		"HeapIdle":      Gauge(rMem.HeapIdle),
		"HeapInuse":     Gauge(rMem.HeapInuse),
		"HeapObjects":   Gauge(rMem.HeapObjects),
		"HeapReleased":  Gauge(rMem.HeapReleased),
		"HeapSys":       Gauge(rMem.HeapSys),
		"LastGC":        Gauge(rMem.LastGC),
		"Lookups":       Gauge(rMem.Lookups),
		"MCacheInuse":   Gauge(rMem.MCacheInuse),
		"MCacheSys":     Gauge(rMem.MCacheSys),
		"MSpanInuse":    Gauge(rMem.MSpanInuse),
		"MSpanSys":      Gauge(rMem.MSpanSys),
		"Mallocs":       Gauge(rMem.Mallocs),
		"NextGC":        Gauge(rMem.NextGC),
		"NumForcedGC":   Gauge(rMem.NumForcedGC),
		"NumGC":         Gauge(rMem.NumGC),
		"OtherSys":      Gauge(rMem.OtherSys),
		"PauseTotalNs":  Gauge(rMem.PauseTotalNs),
		"StackInuse":    Gauge(rMem.StackInuse),
		"StackSys":      Gauge(rMem.StackSys),
		"Sys":           Gauge(rMem.Sys),
		"TotalAlloc":    Gauge(rMem.TotalAlloc),
		"RandomValue":   mStats.RandomValue,
		"PollCount":     mStats.PollCount,
	}
}
